package main

import (
	"net/http"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/user"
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

	// role-restricted
	mux.Handle("POST /v1/orders", role(app.createOrder, user.RoleCustomer))
	mux.Handle("POST /v1/dishes", role(app.createDish, user.RoleRestaurant))
	mux.Handle("PATCH /v1/dishes/{id}", role(app.updateDish, user.RoleRestaurant))
	mux.Handle("POST /v1/dishes/{id}/image", role(app.uploadDishImage, user.RoleRestaurant))

	// catch-all so unmatched URLs still return the JSON error envelope (Day 56)
	mux.HandleFunc("/", app.notFoundRoute)

	return app.recoverPanic(app.secureHeaders(app.enableCORS(app.global.middleware(mux))))
}

func (app *application) healthcheck(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, envelope{
		"data": map[string]string{
			"status": "ok",
			"env":    app.cfg.Env,
		},
	})
}

func (app *application) notFoundRoute(w http.ResponseWriter, _ *http.Request) {
	app.notFound(w, "the requested resource was not found")
}
