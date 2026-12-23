package main

import (
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/auth"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/menu"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/order"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/user"
)

// canView reports whether c may read order o (Day 62 & 72).
// Pure and deny-by-default so any future role starts with no access.
func (app *application) canView(c auth.Claims, o order.Order) bool {
	switch c.Role {
	case user.RoleCustomer:
		return o.UserID == c.Sub
	case user.RoleCourier:
		return o.CourierID == c.Sub
	case user.RoleRestaurant:
		return o.RestaurantID == c.Sub
	}
	return false
}

// canModify reports whether c may change order o.
// Kept separate from canView so rules can evolve independently (Day 72).
func (app *application) canModify(c auth.Claims, o order.Order) bool {
	switch c.Role {
	case user.RoleCustomer:
		return o.UserID == c.Sub
	case user.RoleCourier:
		return o.CourierID == c.Sub
	case user.RoleRestaurant:
		return o.RestaurantID == c.Sub
	}
	return false
}

// canModifyDish reports whether c owns dish d (Day 62 & 64).
func (app *application) canModifyDish(c auth.Claims, d menu.Dish) bool {
	if c.Role != user.RoleRestaurant {
		return false
	}
	return d.RestaurantID == c.Sub
}
