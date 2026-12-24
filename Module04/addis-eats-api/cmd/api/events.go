package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/auth"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/notify"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/order"
)

// sendConfirmation queues the email, so a mail outage can never fail an order.
func (app *application) sendConfirmation(r *http.Request, o order.Order) {
	u, err := app.users.ByID(r.Context(), o.UserID)
	if err != nil {
		app.logger.Printf("no confirmation for order %s: %v", o.ID, err)
		return
	}
	msg := notify.Message{
		Key: "order.confirmed:" + o.ID, UserID: u.ID, Email: u.Email,
		Data: map[string]string{
			"Name": u.Name, "OrderID": o.ID, "Area": o.Area,
			"TotalETB": fmt.Sprintf("%d.%02d", o.TotalSantim/100, o.TotalSantim%100),
		},
	}
	queued := app.pool.Submit(func() {
		// A fresh context: the request's one is cancelled once we respond.
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := app.notifier.Send(ctx, msg); err != nil {
			app.logger.Printf("notification failed for order %s: %v", o.ID, err)
		}
	})
	if !queued {
		app.logger.Printf("notification dropped for order %s: queue full", o.ID)
	}
}

// publishStatus tells every participant who has this order's stream open.
func (app *application) publishStatus(o order.Order) {
	msg, err := json.Marshal(envelope{"type": "order.status", "order_id": o.ID, "status": o.Status})
	if err != nil {
		return
	}
	for _, id := range []string{o.UserID, o.RestaurantID, o.CourierID} {
		if id != "" {
			app.hub.Publish(id, o.ID, msg)
		}
	}
}

// createTicket godoc
// @Summary Get a single-use WebSocket ticket
// @Tags stream
// @Security bearerAuth
// @Success 201 {object} map[string]any
// @Failure 401 {object} ErrorResponse
// @Router /v1/stream/ticket [post]
func (app *application) createTicket(w http.ResponseWriter, r *http.Request) {
	raw, err := app.tickets.Issue(claimsFrom(r).Sub)
	if err != nil {
		app.serverError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, envelope{"data": envelope{"ticket": raw, "expires_in": int(auth.TicketTTL.Seconds())}})
}

// streamOrder godoc
// @Summary Live order status (WebSocket)
// @Tags stream
// @Param id path string true "Order ID"
// @Param ticket query string true "From POST /v1/stream/ticket"
// @Success 101 {string} string "switching protocols"
// @Failure 401,404 {object} ErrorResponse
// @Router /v1/orders/{id}/stream [get]
func (app *application) streamOrder(w http.ResponseWriter, r *http.Request) {
	// Every check happens before the upgrade, while status codes still exist.
	userID, ok := app.tickets.Use(r.URL.Query().Get("ticket"))
	if !ok {
		app.invalidToken(w)
		return
	}
	u, err := app.users.ByID(r.Context(), userID)
	if err != nil {
		app.invalidToken(w)
		return
	}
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
	if !app.canView(auth.Claims{Sub: u.ID, Role: u.Role}, o) {
		app.notFound(w, "order not found")
		return
	}
	// WebSockets bypass CORS, so the origin list is enforced again here.
	hosts := []string{}
	for _, origin := range app.cfg.AllowedOrigins {
		if parsed, err := url.Parse(origin); err == nil {
			hosts = append(hosts, parsed.Host)
		}
	}
	app.hub.Serve(w, r, u.ID, o.ID, hosts)
}
