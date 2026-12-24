package menu

import (
	"context"
	"sort"
	"sync"
)

// MemoryStore holds dishes in memory behind a sync.RWMutex (Day 72).
// Every read returns copies so callers can never mutate internal state.
type MemoryStore struct {
	mu     sync.RWMutex
	dishes map[string]Dish
}

// NewMemoryStore creates an empty menu MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		dishes: make(map[string]Dish),
	}
}

func withImageURL(d Dish) Dish {
	if d.ImageKey != "" {
		d.ImageURL = "/v1/dishes/" + d.ID + "/image"
	} else {
		d.ImageURL = ""
	}
	return d
}

// ByID returns a copy of the dish matching id, or ErrNotFound.
func (s *MemoryStore) ByID(_ context.Context, id string) (Dish, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	d, ok := s.dishes[id]
	if !ok {
		return Dish{}, ErrNotFound
	}
	return withImageURL(d), nil
}

// Page filters, sorts, and pages dishes, returning the page slice and total count together.
func (s *MemoryStore) Page(_ context.Context, f Filter, page, limit int) ([]Dish, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	matched := make([]Dish, 0, len(s.dishes))
	for _, d := range s.dishes {
		if f.RestaurantID != "" && d.RestaurantID != f.RestaurantID {
			continue
		}
		if f.IsFasting != nil && d.IsFasting != *f.IsFasting {
			continue
		}
		if f.Available != nil && d.IsAvailable != *f.Available {
			continue
		}
		matched = append(matched, withImageURL(d))
	}

	sort.Slice(matched, func(i, j int) bool {
		switch f.Sort {
		case "price":
			if matched[i].PriceSantim != matched[j].PriceSantim {
				return matched[i].PriceSantim < matched[j].PriceSantim
			}
		case "-price":
			if matched[i].PriceSantim != matched[j].PriceSantim {
				return matched[i].PriceSantim > matched[j].PriceSantim
			}
		}
		return matched[i].Name < matched[j].Name
	})

	total := len(matched)
	start := (page - 1) * limit
	if start >= total {
		return []Dish{}, total, nil
	}
	end := start + limit
	if end > total {
		end = total
	}
	out := make([]Dish, end-start)
	copy(out, matched[start:end])
	return out, total, nil
}

// Create stores a copy of d.
func (s *MemoryStore) Create(_ context.Context, d Dish) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.dishes[d.ID] = withImageURL(d)
	return nil
}

// Update replaces an existing dish record, or returns ErrNotFound.
func (s *MemoryStore) Update(_ context.Context, d Dish) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.dishes[d.ID]; !ok {
		return ErrNotFound
	}
	s.dishes[d.ID] = withImageURL(d)
	return nil
}

// SetImage updates a dish's image key and verified MIME type and returns the previous key.
func (s *MemoryStore) SetImage(_ context.Context, id, imageKey, imageType string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	d, ok := s.dishes[id]
	if !ok {
		return "", ErrNotFound
	}
	oldKey := d.ImageKey
	d.ImageKey = imageKey
	d.ImageType = imageType
	s.dishes[id] = withImageURL(d)
	return oldKey, nil
}
