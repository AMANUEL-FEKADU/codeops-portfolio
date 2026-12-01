package main

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Amanuel-Fekadu/codeops-portfolio/Module04/addis-eats-api/internal/menu"
	"github.com/Amanuel-Fekadu/codeops-portfolio/Module04/addis-eats-api/internal/order"
)

type createOrderRequest struct {
	DishIDs []string `json:"dish_ids" example:"d1,d3"`
}

// @Summary Health check
// @Description Reports that the API is up.
// @Tags system
// @Produce json
// @Success 200 {object} HealthResponse
// @Router /v1/health [get]
func (app *application) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, envelope{"data": map[string]string{"status": "available"}})
}

// @Summary Create order
// @Description Creates an order from a list of dish ids.
// @Tags orders
// @Accept json
// @Produce json
// @Param request body createOrderRequest true "Dish ids"
// @Success 201 {object} OrderResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /v1/orders [post]
func (app *application) createOrder(w http.ResponseWriter, r *http.Request) {
	var input createOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		app.badRequest(w, "invalid JSON payload")
		return
	}

	newOrder, err := app.orders.Create(input.DishIDs)
	switch {
	case errors.Is(err, order.ErrInvalidItems), errors.Is(err, menu.ErrNotFound):
		app.badRequest(w, err.Error())
	case err != nil:
		app.handleError(w, r, err)
	default:
		writeJSON(w, http.StatusCreated, envelope{"data": newOrder})
	}
}

// @Summary List orders
// @Description Returns every order placed so far.
// @Tags orders
// @Produce json
// @Success 200 {object} OrderListResponse
// @Failure 500 {object} ErrorResponse
// @Router /v1/orders [get]
func (app *application) listOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := app.orders.All()
	if err != nil {
		app.handleError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, envelope{"data": orders})
}

// @Summary Fetch order details
// @Description Retrieves an existing order by id.
// @Tags orders
// @Produce json
// @Param id path string true "Order ID"
// @Success 200 {object} OrderResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /v1/orders/{id} [get]
func (app *application) showOrder(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "order not found")
		return
	}
	ord, err := app.orders.ByID(id)
	if err != nil {
		app.handleError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, envelope{"data": ord})
}