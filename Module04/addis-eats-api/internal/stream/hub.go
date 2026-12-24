// Package stream pushes order events over WebSockets.
// The socket is best-effort; GET /v1/orders/{id} stays the source of truth.
package stream

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
)

const maxPerUser = 5

type client struct {
	send chan []byte // small buffer: a client that falls behind is dropped
	kick context.CancelFunc
}

type Hub struct {
	mu     sync.Mutex
	byUser map[string]map[*client]bool
	closed bool
}

func NewHub() *Hub { return &Hub{byUser: map[string]map[*client]bool{}} }

// Serve upgrades the request and blocks until the socket ends.
// Do every permission check before calling it: after the upgrade there are no status codes.
func (h *Hub) Serve(w http.ResponseWriter, r *http.Request, userID, topic string, origins []string) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: origins})
	if err != nil {
		return // Accept has already answered
	}
	defer conn.CloseNow()
	conn.SetReadLimit(32 << 10)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute) // forces re-authentication
	defer cancel()
	c := &client{send: make(chan []byte, 16), kick: cancel}
	key := userID + "/" + topic
	if !h.add(userID, key, c) {
		conn.Close(websocket.StatusTryAgainLater, "too many connections")
		return
	}
	defer h.remove(key, c)

	ctx = conn.CloseRead(ctx) // reads and discards, so pings and closes are processed
	ping := time.NewTicker(30 * time.Second)
	defer ping.Stop()
	for { // this is the only goroutine that writes
		var err error
		select {
		case <-ctx.Done():
			conn.Close(websocket.StatusGoingAway, "reconnect")
			return
		case msg := <-c.send:
			writeCtx, done := context.WithTimeout(ctx, 5*time.Second)
			err = conn.Write(writeCtx, websocket.MessageText, msg)
			done()
		case <-ping.C:
			pingCtx, done := context.WithTimeout(ctx, 10*time.Second)
			err = conn.Ping(pingCtx)
			done()
		}
		if err != nil {
			return
		}
	}
}

func (h *Hub) add(userID, key string, c *client) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	open := 0
	for k, set := range h.byUser {
		if len(k) > len(userID) && k[:len(userID)+1] == userID+"/" {
			open += len(set)
		}
	}
	if h.closed || open >= maxPerUser {
		return false
	}
	if h.byUser[key] == nil {
		h.byUser[key] = map[*client]bool{}
	}
	h.byUser[key][c] = true
	return true
}

func (h *Hub) remove(key string, c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.byUser[key], c)
	if len(h.byUser[key]) == 0 {
		delete(h.byUser, key)
	}
}

// Publish sends to one user's sockets for one order. It never blocks.
func (h *Hub) Publish(userID, topic string, msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.byUser[userID+"/"+topic] {
		select {
		case c.send <- msg:
		default:
			c.kick() // too slow: disconnect; it will reconnect and refetch
		}
	}
}

// Close ends every socket; http.Server.Shutdown does not track upgraded connections.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for _, set := range h.byUser {
		for c := range set {
			c.kick()
		}
	}
}
