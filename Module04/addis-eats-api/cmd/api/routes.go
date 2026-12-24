package main

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"

	_ "github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/docs" // the generated OpenAPI document
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/user"
)

// routes groups every endpoint into public, authenticated, and role-restricted
// sections so the file can be read directly against the Day 62 permission matrix (Day 73).
func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	authed := func(h http.HandlerFunc) http.Handler {
		return app.requireAuth(h)
	}
	role := func(h http.HandlerFunc, rs ...user.Role) http.Handler {
		return app.requireAuth(app.requireRole(rs...)(h))
	}

	// public
	mux.HandleFunc("GET /v1/healthcheck", app.healthcheck)
	mux.HandleFunc("GET /v1/dishes", app.listDishes)
	mux.HandleFunc("GET /v1/dishes/{id}", app.showDish)
	mux.HandleFunc("GET /v1/dishes/{id}/image", app.showDishImage)
	mux.Handle("POST /v1/auth/login", app.loginRL.middleware(http.HandlerFunc(app.login)))
	mux.HandleFunc("POST /v1/auth/refresh", app.refreshTokens)

	// authenticated, any role
	mux.Handle("GET /v1/orders", authed(app.listOrders))
	mux.Handle("GET /v1/orders/{id}", authed(app.showOrder))
	mux.Handle("PATCH /v1/orders/{id}", authed(app.updateOrder))

	mux.Handle("POST /v1/stream/ticket", authed(app.createTicket))
	mux.HandleFunc("GET /v1/orders/{id}/stream", app.streamOrder) // authenticated by ticket
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

	// role-restricted
	mux.Handle("POST /v1/orders", role(app.createOrder, user.RoleCustomer))
	mux.Handle("POST /v1/dishes", role(app.createDish, user.RoleRestaurant))
	mux.Handle("PATCH /v1/dishes/{id}", role(app.updateDish, user.RoleRestaurant))
	mux.Handle("POST /v1/dishes/{id}/image", role(app.uploadDishImage, user.RoleRestaurant))

	// The general limit is per user when a valid token is sent, else per IP.
	app.global.keyFor = app.clientKey

	return app.recoverPanic(app.requestID(app.logRequest(
		app.secureHeaders(app.enableCORS(app.rateLimit(app.jsonFallback(mux)))))))
}

// jsonFallback keeps the mux's own 404 and 405 but sends them in our envelope.
func (app *application) jsonFallback(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r) // ServeHTTP, so PathValue is filled in
			return
		}
		probe := &probeWriter{header: http.Header{}, status: http.StatusNotFound}
		h.ServeHTTP(probe, r)
		if allow := probe.header.Get("Allow"); allow != "" {
			w.Header().Set("Allow", allow)
		}
		writeError(w, probe.status, http.StatusText(probe.status))
	})
}

type probeWriter struct {
	header http.Header
	status int
}

func (p *probeWriter) Header() http.Header         { return p.header }
func (p *probeWriter) Write(b []byte) (int, error) { return len(b), nil }
func (p *probeWriter) WriteHeader(code int)        { p.status = code }

// healthcheck godoc
// @Summary Health check
// @Tags system
// @Success 200 {object} map[string]any
// @Router /v1/healthcheck [get]
func (app *application) healthcheck(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, envelope{
		"data": map[string]string{
			"status": "ok",
			"env":    app.cfg.Env,
		},
	})
}
