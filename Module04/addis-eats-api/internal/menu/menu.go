package menu

import "errors"

// ErrNotFound is returned when a dish does not exist.
var ErrNotFound = errors.New("dish not found")

// Dish represents a menu item with snake_case JSON tags.
type Dish struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	PriceSantim int    `json:"price_santim"`
	IsFasting   bool   `json:"is_fasting"`
	Note        string `json:"note,omitempty"`
	CostSantim  int    `json:"-"` // internal only, never sent to clients
}

// SortFields lists the sort values the API accepts.
var SortFields = []string{"name", "-name", "price", "-price"}

// Query holds the filter and sort options for listing dishes.
type Query struct {
	Sort    string
	Fasting *bool // nil means "do not filter"
}

// DishReader defines read capabilities for menu items.
type DishReader interface {
	All() ([]Dish, error)
	ByID(id string) (Dish, error)
	Page(q Query, page, limit int) ([]Dish, int, error)
	ETag(q Query) string
}