package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

// TicketTTL is short because a ticket travels in a URL.
const TicketTTL = 30 * time.Second

type ticket struct {
	userID  string
	expires time.Time
}

// Tickets are single-use passes for opening a WebSocket, which cannot send headers from a browser.
type Tickets struct {
	mu    sync.Mutex
	items map[[32]byte]ticket // keyed by hash
}

func NewTickets() *Tickets { return &Tickets{items: map[[32]byte]ticket{}} }

func (t *Tickets) Issue(userID string) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	raw := hex.EncodeToString(b)
	t.mu.Lock()
	defer t.mu.Unlock()
	for k, v := range t.items { // drop expired tickets as we go
		if time.Now().After(v.expires) {
			delete(t.items, k)
		}
	}
	t.items[sha256.Sum256([]byte(raw))] = ticket{userID, time.Now().Add(TicketTTL)}
	return raw, nil
}

// Use returns the owner and burns the ticket under the same lock.
func (t *Tickets) Use(raw string) (string, bool) {
	key := sha256.Sum256([]byte(raw))
	t.mu.Lock()
	defer t.mu.Unlock()
	v, ok := t.items[key]
	delete(t.items, key)
	if !ok || time.Now().After(v.expires) {
		return "", false
	}
	return v.userID, true
}
