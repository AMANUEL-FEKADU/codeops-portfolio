package main

import (
	"testing"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/auth"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/order"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/user"
)

// TestPolicyFunctions covers 3 roles x 3 ownership states + unknown role deny-by-default (Day 72).
func TestPolicyFunctions(t *testing.T) {
	app := &application{}
	o := order.Order{
		ID:           "o-1",
		UserID:       "u-almaz",
		CourierID:    "u-dawit",
		RestaurantID: "u-kategna",
	}

	tests := []struct {
		name   string
		claims auth.Claims
		want   bool
	}{
		{"customer owns order", auth.Claims{Sub: "u-almaz", Role: user.RoleCustomer}, true},
		{"customer does not own order", auth.Claims{Sub: "u-other", Role: user.RoleCustomer}, false},
		{"courier assigned", auth.Claims{Sub: "u-dawit", Role: user.RoleCourier}, true},
		{"courier unassigned", auth.Claims{Sub: "u-other", Role: user.RoleCourier}, false},
		{"restaurant owns menu", auth.Claims{Sub: "u-kategna", Role: user.RoleRestaurant}, true},
		{"restaurant other menu", auth.Claims{Sub: "u-yod", Role: user.RoleRestaurant}, false},
		{"unknown role denied", auth.Claims{Sub: "u-almaz", Role: user.Role("admin")}, false},
		{"empty claims denied", auth.Claims{}, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := app.canView(tc.claims, o); got != tc.want {
				t.Errorf("canView(%+v) = %v, want %v", tc.claims, got, tc.want)
			}
			if got := app.canModify(tc.claims, o); got != tc.want {
				t.Errorf("canModify(%+v) = %v, want %v", tc.claims, got, tc.want)
			}
		})
	}
}
