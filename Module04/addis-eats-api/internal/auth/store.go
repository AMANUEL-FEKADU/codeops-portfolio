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
	Take(ctx context.Context, hash string) (RefreshToken, error)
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

// Take looks a token up and deletes it under one lock, so it works exactly once.
func (s *MemoryRefreshStore) Take(_ context.Context, hash string) (RefreshToken, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rt, ok := s.tokens[hash]
	if !ok {
		return RefreshToken{}, ErrRefreshNotFound
	}
	delete(s.tokens, hash)
	return rt, nil
}
