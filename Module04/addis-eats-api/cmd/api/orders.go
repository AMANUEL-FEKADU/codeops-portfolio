package main

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/delivery"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/menu"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/order"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/user"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/validator"
)

type orderItemRequest struct {
	DishID   string `json:"dish_id"`
	Quantity int    `json:"quantity"`
}

type createOrderRequest struct {
	Area  string             `json:"area"`
	Items []orderItemRequest `json:"items"`
}

func (in createOrderRequest) Validate(v *validator.Validator) {
	v.Check(in.Area != "", "area", "must be provided")
	if in.Area != "" {
		v.Check(validator.In(in.Area, delivery.ServedAreas...), "area", "must be a served delivery area")
	}
	v.Check(len(in.Items) > 0, "items", "must not be empty")
	v.Check(len(in.Items) <= 50, "items", "must not contain more than 50 items")

	for i, item := range in.Items {
		v.Check(item.DishID != "", fmt.Sprintf("items[%d].dish_id", i), "must be provided")
		v.Check(item.Quantity >= 1 && item.Quantity <= 20, fmt.Sprintf("items[%d].quantity", i), "must be between 1 and 20")
	}
}

// updateOrderRequest only allows status — never total_santim or user_id (Day 63 & 73).
type updateOrderRequest struct {
	Status *string `json:"status"`
}

func (in updateOrderRequest) Validate(v *validator.Validator) {
	v.Check(in.Status != nil && *in.Status != "", "status", "must be provided")
	if in.Status != nil && *in.Status != "" {
		v.Check(order.ValidStatus(order.Status(*in.Status)), "status", "must be a valid order status")
	}
}

// createOrder godoc
// @Summary Place an order
// @Tags orders
// @Security bearerAuth
// @Param request body createOrderRequest true "Order"
// @Success 201 {object} order.Order
// @Failure 400,401,403,422,429 {object} ErrorResponse
// @Router /v1/orders [post]
func (app *application) createOrder(w http.ResponseWriter, r *http.Request) {
	var in createOrderRequest
	if err := decodeJSON(w, r, &in); err != nil {
		app.badRequest(w, err.Error())
		return
	}

	v := validator.New()
	in.Validate(v)
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	claims := claimsFrom(r)
	items := make([]order.OrderItem, 0, len(in.Items))
	restaurantID := ""

	for i, reqItem := range in.Items {
		d, err := app.dishes.ByID(r.Context(), reqItem.DishID)
		if err != nil {
			if errors.Is(err, menu.ErrNotFound) {
				v.AddError(fmt.Sprintf("items[%d].dish_id", i), "unknown dish")
				continue
			}
			app.handleError(w, err)
			return
		}
		if !d.IsAvailable {
			v.AddError(fmt.Sprintf("items[%d].dish_id", i), "dish is currently unavailable")
			continue
		}
		if restaurantID == "" {
			restaurantID = d.RestaurantID
		} else if d.RestaurantID != restaurantID {
			v.AddError(fmt.Sprintf("items[%d].dish_id", i), "all items must belong to the same restaurant")
			continue
		}
		items = append(items, order.OrderItem{
			DishID:     d.ID,
			Name:       d.Name,
			Quantity:   reqItem.Quantity,
			UnitSantim: d.PriceSantim,
		})
	}
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	o, err := order.NewOrder(claims.Sub, restaurantID, in.Area, items)
	if err != nil {
		app.handleError(w, err)
		return
	}

	if err := app.orders.Create(r.Context(), o); err != nil {
		app.handleError(w, err)
		return
	}

	app.sendConfirmation(r, o)

	w.Header().Set("Location", "/v1/orders/"+o.ID)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, envelope{"data": o})
}

// listOrders scopes the query by token role (never from query parameters) — Day 72.
// listOrders godoc
// @Summary List your orders
// @Tags orders
// @Security bearerAuth
// @Param status query string false "Status"
// @Param page query int false "Page"
// @Param limit query int false "Max 100"
// @Success 200 {object} map[string]any
// @Failure 401,422 {object} ErrorResponse
// @Router /v1/orders [get]
func (app *application) listOrders(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	v := validator.New()

	f := order.Filter{}
	if rawStatus := qs.Get("status"); rawStatus != "" {
		st := order.Status(rawStatus)
		if !order.ValidStatus(st) {
			v.AddError("status", "must be a valid order status")
		} else {
			f.Status = &st
		}
	}

	page := readInt(qs, "page", 1, v)
	limit := clamp(readInt(qs, "limit", 20, v), 1, 100)
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	claims := claimsFrom(r)
	switch claims.Role {
	case user.RoleCustomer:
		f.UserID = claims.Sub
	case user.RoleCourier:
		f.CourierID = claims.Sub
	case user.RoleRestaurant:
		f.RestaurantID = claims.Sub
	default:
		app.forbidden(w)
		return
	}

	orders, total, err := app.orders.Page(r.Context(), f, page, limit)
	if err != nil {
		app.handleError(w, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{
		"data": orders,
		"meta": pageMeta(page, limit, total),
	})
}

// showOrder godoc
// @Summary Fetch one order
// @Tags orders
// @Security bearerAuth
// @Param id path string true "ID"
// @Success 200 {object} order.Order
// @Failure 401,404 {object} ErrorResponse
// @Router /v1/orders/{id} [get]
func (app *application) showOrder(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "order not found")
		return
	}

	o, err := app.orders.ByID(r.Context(), id)
	if err != nil {
		app.handleError(w, err)
		return
	}

	claims := claimsFrom(r)
	if !app.canView(claims, o) {
		app.notFound(w, "order not found")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{"data": o})
}

// updateOrder enforces existence (404), ownership (404), and legality (422) in that order (Day 72).
// updateOrder godoc
// @Summary Change an order status
// @Tags orders
// @Security bearerAuth
// @Param id path string true "ID"
// @Param request body updateOrderRequest true "Status"
// @Success 200 {object} order.Order
// @Failure 400,401,404,422 {object} ErrorResponse
// @Router /v1/orders/{id} [patch]
func (app *application) updateOrder(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "order not found")
		return
	}

	var in updateOrderRequest
	if err := decodeJSON(w, r, &in); err != nil {
		app.badRequest(w, err.Error())
		return
	}

	v := validator.New()
	in.Validate(v)
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	o, err := app.orders.ByID(r.Context(), id)
	if err != nil {
		app.handleError(w, err)
		return
	}

	claims := claimsFrom(r)
	if !app.canModify(claims, o) {
		app.notFound(w, "order not found")
		return
	}

	next := order.Status(*in.Status)
	if !order.CanTransition(o.Status, next, claims.Role) {
		app.failedValidation(w, map[string]string{
			"status": fmt.Sprintf("cannot move from %s to %s", o.Status, next),
		})
		return
	}

	// The design has no assignment endpoint, so accepting an order assigns the courier.
	courier := ""
	if next == order.Accepted {
		courier = app.courierID
	}
	updated, err := app.orders.SetStatus(r.Context(), o.ID, o.Status, next, courier)
	if err != nil {
		app.handleError(w, err)
		return
	}

	app.publishStatus(updated) // only after the change is saved
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{"data": updated})
}
