package order

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/delivery"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/validator"
)

// ServiceFeePercent is the 5% service fee calculated on subtotal only (Day 52).
const ServiceFeePercent = 5

// ErrNotFound is returned when no order matches the lookup ID.
var ErrNotFound = errors.New("order not found")

// ErrStale means the status changed between the handler's read and its write.
var ErrStale = errors.New("order status changed, fetch it again")

// OrderItem copies unit_santim at order time so later menu price changes never rewrite history (Day 71).
type OrderItem struct {
	DishID     string `json:"dish_id"`
	Name       string `json:"name"`
	Quantity   int    `json:"quantity"`
	UnitSantim int    `json:"unit_santim"`
}

// Order stores all three fee components alongside TotalSantim (Day 71).
type Order struct {
	ID             string      `json:"id"`
	UserID         string      `json:"user_id"`
	CourierID      string      `json:"courier_id,omitempty"`
	RestaurantID   string      `json:"restaurant_id"`
	Area           string      `json:"area"`
	Status         Status      `json:"status"`
	Items          []OrderItem `json:"items"`
	SubtotalSantim int         `json:"subtotal_santim"`
	DeliverySantim int         `json:"delivery_santim"`
	ServiceSantim  int         `json:"service_santim"`
	TotalSantim    int         `json:"total_santim"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
}

// Filter scopes and narrows GET /v1/orders at the store layer (Day 62 & 72).
type Filter struct {
	UserID       string
	CourierID    string
	RestaurantID string
	Status       *Status
}

// ComputeServiceFee returns 5% of subtotal truncated down to the santim via integer division.
func ComputeServiceFee(subtotalSantim int) int {
	return (subtotalSantim * ServiceFeePercent) / 100
}

// NewOrder validates invariants and computes subtotal, delivery, service fee, and total.
func NewOrder(userID, restaurantID, area string, items []OrderItem) (Order, error) {
	v := validator.New()
	v.Check(userID != "", "user_id", "must be provided")
	v.Check(restaurantID != "", "restaurant_id", "must be provided")
	v.Check(validator.In(area, delivery.ServedAreas...), "area", "must be a served delivery area")
	v.Check(len(items) > 0, "items", "must not be empty")
	v.Check(len(items) <= 50, "items", "must not exceed 50 items")

	subtotal := 0
	for i, item := range items {
		if item.DishID == "" {
			v.AddError(fmt.Sprintf("items[%d].dish_id", i), "must be provided")
		}
		if item.Quantity < 1 || item.Quantity > 20 {
			v.AddError(fmt.Sprintf("items[%d].quantity", i), "must be between 1 and 20")
		}
		if item.UnitSantim <= 0 {
			v.AddError(fmt.Sprintf("items[%d].unit_santim", i), "must be greater than zero")
		}
		subtotal += item.UnitSantim * item.Quantity
	}

	if !v.Valid() {
		return Order{}, &validator.Error{Fields: v.Errors}
	}

	deliveryFee, err := delivery.FeeSantim(area, subtotal)
	if err != nil {
		return Order{}, err
	}
	serviceFee := ComputeServiceFee(subtotal)
	total := subtotal + deliveryFee + serviceFee

	id, err := newID()
	if err != nil {
		return Order{}, err
	}

	now := time.Now().UTC()
	copiedItems := make([]OrderItem, len(items))
	copy(copiedItems, items)

	return Order{
		ID:             id,
		UserID:         userID,
		RestaurantID:   restaurantID,
		Area:           area,
		Status:         Pending,
		Items:          copiedItems,
		SubtotalSantim: subtotal,
		DeliverySantim: deliveryFee,
		ServiceSantim:  serviceFee,
		TotalSantim:    total,
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

// Store defines order persistence with context on every method (Day 71/72).
type Store interface {
	ByID(ctx context.Context, id string) (Order, error)
	Page(ctx context.Context, f Filter, page, limit int) ([]Order, int, error)
	Create(ctx context.Context, o Order) error
	// SetStatus writes only if the status is still from. A non-empty courierID assigns a courier.
	SetStatus(ctx context.Context, id string, from, to Status, courierID string) (Order, error)
}

// newID uses crypto/rand so order IDs cannot be guessed sequentially (Day 55).
func newID() (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate order id: %w", err)
	}
	return "o-" + hex.EncodeToString(b), nil
}
