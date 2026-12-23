package menu

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/validator"
)

// MaxDishPriceSantim is 5,000.00 ETB expressed in santim (Day 58).
const MaxDishPriceSantim = 5_000_00

// SortFields is the allow-list for sorting GET /v1/dishes (Day 56).
var SortFields = []string{"name", "price", "-price"}

// ErrNotFound is returned when no dish matches the given ID.
var ErrNotFound = errors.New("dish not found")

// Dish represents a menu item priced in integer santim.
type Dish struct {
	ID           string `json:"id"`
	RestaurantID string `json:"restaurant_id"`
	Name         string `json:"name"`
	PriceSantim  int    `json:"price_santim"`
	IsFasting    bool   `json:"is_fasting"`
	IsAvailable  bool   `json:"is_available"`
	ImageKey     string `json:"-"`
	ImageType    string `json:"-"`
	ImageURL     string `json:"image_url,omitempty"`
}

// Filter holds optional query filters for dishes.
// Pointers distinguish "false" from "not provided" (Day 56 & 72).
type Filter struct {
	RestaurantID string
	IsFasting    *bool
	Available    *bool
	Sort         string
}

// NewDish constructs a valid Dish through the domain layer (Day 72).
func NewDish(restaurantID, name string, priceSantim int, isFasting bool) (Dish, error) {
	v := validator.New()
	v.Check(restaurantID != "", "restaurant_id", "must be provided")
	v.Check(name != "", "name", "must be provided")
	v.Check(len([]rune(name)) <= 80, "name", "must not exceed 80 characters")
	v.Check(priceSantim > 0, "price_santim", "must be greater than zero")
	v.Check(priceSantim <= MaxDishPriceSantim, "price_santim", "must not exceed 5,000.00 ETB")
	v.Check(priceSantim%25 == 0, "price_santim", "must be a multiple of 25 santim")
	if !v.Valid() {
		return Dish{}, &validator.Error{Fields: v.Errors}
	}

	id, err := newID()
	if err != nil {
		return Dish{}, err
	}

	return Dish{
		ID:           id,
		RestaurantID: restaurantID,
		Name:         name,
		PriceSantim:  priceSantim,
		IsFasting:    isFasting,
		IsAvailable:  true,
	}, nil
}

// Store defines menu persistence with context on every method (Day 71/72).
type Store interface {
	ByID(ctx context.Context, id string) (Dish, error)
	Page(ctx context.Context, f Filter, page, limit int) ([]Dish, int, error)
	Create(ctx context.Context, d Dish) error
	Update(ctx context.Context, d Dish) error
	SetImage(ctx context.Context, id, imageKey, imageType string) (string, error)
}

// newID uses crypto/rand so dish IDs cannot be enumerated sequentially (Day 55).
func newID() (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate dish id: %w", err)
	}
	return "d-" + hex.EncodeToString(b), nil
}
