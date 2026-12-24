package order

import (
	"errors"
	"testing"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/user"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/validator"
)

// TestTransitionGrid checks the entire matrix (states x states x 3 roles)
// and asserts that exactly 6 transitions are permitted (Day 72).
func TestTransitionGrid(t *testing.T) {
	roles := []user.Role{user.RoleCustomer, user.RoleCourier, user.RoleRestaurant}
	expected := map[transition]bool{
		{Pending, Cancelled, user.RoleCustomer}:    true,
		{Pending, Accepted, user.RoleRestaurant}:   true,
		{Pending, Cancelled, user.RoleRestaurant}:  true,
		{Accepted, Preparing, user.RoleRestaurant}: true,
		{Preparing, OnTheWay, user.RoleCourier}:    true,
		{OnTheWay, Delivered, user.RoleCourier}:    true,
	}

	if n := len(AllStatuses) * len(AllStatuses) * len(roles); n != 108 {
		t.Fatalf("grid has %d combinations, want 108", n)
	}

	allowedCount := 0
	for _, from := range AllStatuses {
		for _, to := range AllStatuses {
			for _, role := range roles {
				got := CanTransition(from, to, role)
				want := expected[transition{from: from, to: to, role: role}]
				if got != want {
					t.Errorf("CanTransition(%s, %s, %s) = %v, want %v", from, to, role, got, want)
				}
				if got {
					allowedCount++
				}
			}
		}
	}
	if allowedCount != 6 {
		t.Fatalf("expected exactly 6 allowed transitions, got %d", allowedCount)
	}
}

// TestOrderTotal verifies all four areas, the free-delivery threshold, and integer truncation (Day 72).
func TestOrderTotal(t *testing.T) {
	tests := []struct {
		name         string
		area         string
		unitSantim   int
		qty          int
		wantDelivery int
		wantService  int
		wantTotal    int
	}{
		{name: "bole under threshold", area: "Bole", unitSantim: 10000, qty: 1, wantDelivery: 3000, wantService: 500, wantTotal: 13500},
		{name: "kazanchis under threshold", area: "Kazanchis", unitSantim: 10000, qty: 1, wantDelivery: 3500, wantService: 500, wantTotal: 14000},
		{name: "piassa under threshold", area: "Piassa", unitSantim: 10000, qty: 1, wantDelivery: 4000, wantService: 500, wantTotal: 14500},
		{name: "megenagna under threshold", area: "Megenagna", unitSantim: 10000, qty: 1, wantDelivery: 4500, wantService: 500, wantTotal: 15000},
		{name: "free delivery at 500 ETB", area: "Megenagna", unitSantim: 25000, qty: 2, wantDelivery: 0, wantService: 2500, wantTotal: 52500},
		{name: "service fee truncates down", area: "Bole", unitSantim: 10025, qty: 1, wantDelivery: 3000, wantService: 501, wantTotal: 13526},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			o, err := NewOrder("u-almaz", "u-kategna", tc.area, []OrderItem{
				{DishID: "d-1", Name: "Shiro", Quantity: tc.qty, UnitSantim: tc.unitSantim},
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if o.DeliverySantim != tc.wantDelivery {
				t.Errorf("delivery = %d, want %d", o.DeliverySantim, tc.wantDelivery)
			}
			if o.ServiceSantim != tc.wantService {
				t.Errorf("service = %d, want %d", o.ServiceSantim, tc.wantService)
			}
			if o.TotalSantim != tc.wantTotal {
				t.Errorf("total = %d, want %d", o.TotalSantim, tc.wantTotal)
			}
		})
	}
}

// TestValidationBranches checks empty items, bad area, and out-of-range quantities (Day 72).
func TestValidationBranches(t *testing.T) {
	tests := []struct {
		name      string
		area      string
		items     []OrderItem
		wantField string
	}{
		{
			name:      "empty items",
			area:      "Bole",
			items:     nil,
			wantField: "items",
		},
		{
			name:      "unserved area",
			area:      "Ayat",
			items:     []OrderItem{{DishID: "d-1", Name: "Shiro", Quantity: 1, UnitSantim: 12000}},
			wantField: "area",
		},
		{
			name:      "quantity too high",
			area:      "Bole",
			items:     []OrderItem{{DishID: "d-1", Name: "Shiro", Quantity: 25, UnitSantim: 12000}},
			wantField: "items[0].quantity",
		},
		{
			name:      "quantity zero",
			area:      "Bole",
			items:     []OrderItem{{DishID: "d-1", Name: "Shiro", Quantity: 0, UnitSantim: 12000}},
			wantField: "items[0].quantity",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewOrder("u-almaz", "u-kategna", tc.area, tc.items)
			var vErr *validator.Error
			if !errors.As(err, &vErr) {
				t.Fatalf("expected *validator.Error, got %v", err)
			}
			if _, ok := vErr.Fields[tc.wantField]; !ok {
				t.Errorf("expected field error on %q, got %v", tc.wantField, vErr.Fields)
			}
		})
	}
}
