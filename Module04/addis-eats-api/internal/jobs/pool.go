// Package jobs runs background work on a fixed number of workers.
package jobs

import (
	"context"
	"log/slog"
	"sync"
)

type Pool struct {
	mu     sync.RWMutex
	closed bool
	queue  chan func()
	wg     sync.WaitGroup
}

func New(workers, size int, log *slog.Logger) *Pool {
	p := &Pool{queue: make(chan func(), size)}
	for range workers {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for job := range p.queue {
				func() {
					// The HTTP recovery middleware does not cover this goroutine.
					defer func() {
						if rec := recover(); rec != nil {
							log.Error("job panicked", "panic", rec)
						}
					}()
					job()
				}()
			}
		}()
	}
	return p
}

// Submit never blocks. It returns false when the queue is full or the pool is closing.
func (p *Pool) Submit(job func()) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.closed {
		return false
	}
	select {
	case p.queue <- job:
		return true
	default:
		return false
	}
}

// Shutdown stops intake and waits for queued jobs, up to the context deadline.
func (p *Pool) Shutdown(ctx context.Context) error {
	p.mu.Lock()
	if !p.closed {
		p.closed = true
		close(p.queue)
	}
	p.mu.Unlock()
	done := make(chan struct{})
	go func() { p.wg.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
