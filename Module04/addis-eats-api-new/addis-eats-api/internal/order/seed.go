package order

import (
	"context"
	"time"
)

// Seed creates sample orders across all three roles so GET /v1/orders returns
// different scoped totals immediately on first run (Day 72).
func Seed(ctx context.Context, s Store) error {
	now := time.Now().UTC()
	samples := []Order{
		{
			ID:             "o-seed-1",
			UserID:         "u-almaz",
			RestaurantID:   "u-kategna",
			Area:           "Bole",
			Status:         Pending,
			Items:          []OrderItem{{DishID: "d-1", Name: "Shiro Tagabino", Quantity: 2, UnitSantim: 18500}},
			SubtotalSantim: 37000,
			DeliverySantim: 3000,
			ServiceSantim:  1850,
			TotalSantim:    41850,
			CreatedAt:      now.Add(-20 * time.Minute),
			UpdatedAt:      now.Add(-20 * time.Minute),
		},
		{
			ID:             "o-seed-2",
			UserID:         "u-almaz",
			CourierID:      "u-dawit",
			RestaurantID:   "u-yod",
			Area:           "Kazanchis",
			Status:         Delivered,
			Items:          []OrderItem{{DishID: "d-7", Name: "Derek Tibs", Quantity: 2, UnitSantim: 36000}},
			SubtotalSantim: 72000,
			DeliverySantim: 0,
			ServiceSantim:  3600,
			TotalSantim:    75600,
			CreatedAt:      now.Add(-2 * time.Hour),
			UpdatedAt:      now.Add(-1 * time.Hour),
		},
		{
			ID:             "o-seed-3",
			UserID:         "u-almaz",
			CourierID:      "u-dawit",
			RestaurantID:   "u-kategna",
			Area:           "Piassa",
			Status:         Preparing,
			Items:          []OrderItem{{DishID: "d-2", Name: "Doro Wat (ዶሮ ወጥ)", Quantity: 1, UnitSantim: 38000}},
			SubtotalSantim: 38000,
			DeliverySantim: 4000,
			ServiceSantim:  1900,
			TotalSantim:    43900,
			CreatedAt:      now.Add(-10 * time.Minute),
			UpdatedAt:      now.Add(-5 * time.Minute),
		},
	}

	for _, o := range samples {
		if err := s.Create(ctx, o); err != nil {
			return err
		}
	}
	return nil
}
