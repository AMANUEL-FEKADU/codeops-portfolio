package user

import (
	"context"
	"sync"
)

// MemoryStore is an in-memory user store guarded by sync.RWMutex (Day 72).
// Methods return copies so callers cannot mutate internal state without a lock.
type MemoryStore struct {
	mu      sync.RWMutex
	byID    map[string]User
	byPhone map[string]string
}

// NewMemoryStore creates an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		byID:    make(map[string]User),
		byPhone: make(map[string]string),
	}
}

func (s *MemoryStore) clone(u User) User {
	cp := u
	if u.PasswordHash != nil {
		cp.PasswordHash = make([]byte, len(u.PasswordHash))
		copy(cp.PasswordHash, u.PasswordHash)
	}
	return cp
}

// ByID returns a copy of the user with the given id, or ErrNotFound.
func (s *MemoryStore) ByID(_ context.Context, id string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.byID[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return s.clone(u), nil
}

// ByPhone returns a copy of the user with the normalised phone number, or ErrNotFound.
func (s *MemoryStore) ByPhone(_ context.Context, phone string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	id, ok := s.byPhone[phone]
	if !ok {
		return User{}, ErrNotFound
	}
	return s.clone(s.byID[id]), nil
}

// Create stores a copy of u indexed by both ID and phone.
func (s *MemoryStore) Create(_ context.Context, u User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	cp := s.clone(u)
	s.byID[cp.ID] = cp
	s.byPhone[string(cp.Phone)] = cp.ID
	return nil
}
