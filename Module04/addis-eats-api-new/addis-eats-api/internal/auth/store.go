package auth

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrRefreshNotFound is returned when a hashed refresh token does not exist.
var ErrRefreshNotFound = errors.New("refresh token not found")

// RefreshToken represents a stored, hashed, single-use refresh token (Day 61).
type RefreshToken struct {
	Hash      string
	UserID    string
	ExpiresAt time.Time
}

// RefreshStore defines persistence for opaque refresh tokens.
type RefreshStore interface {
	Save(ctx context.Context, rt RefreshToken) error
	Lookup(ctx context.Context, hash string) (RefreshToken, error)
	Delete(ctx context.Context, hash string) error
}

// MemoryRefreshStore stores hashed refresh tokens behind a mutex.
type MemoryRefreshStore struct {
	mu     sync.RWMutex
	tokens map[string]RefreshToken
}

// NewMemoryRefreshStore creates an empty refresh token store.
func NewMemoryRefreshStore() *MemoryRefreshStore {
	return &MemoryRefreshStore{
		tokens: make(map[string]RefreshToken),
	}
}

// Save stores a copy of rt keyed by its hash.
func (s *MemoryRefreshStore) Save(_ context.Context, rt RefreshToken) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.tokens[rt.Hash] = rt
	return nil
}

// Lookup retrieves a copy of the stored token for hash, or ErrRefreshNotFound.
func (s *MemoryRefreshStore) Lookup(_ context.Context, hash string) (RefreshToken, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rt, ok := s.tokens[hash]
	if !ok {
		return RefreshToken{}, ErrRefreshNotFound
	}
	return rt, nil
}

// Delete removes a refresh token so it can never be reused (rotation).
func (s *MemoryRefreshStore) Delete(_ context.Context, hash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.tokens, hash)
	return nil
}
