package main

import (
	"net/http"

	_ "github.com/Amanuel-Fekadu/codeops-portfolio/Module04/addis-eats-api/docs"
	httpSwagger "github.com/swaggo/http-swagger"
)

type middleware func(http.Handler) http.Handler

// chain applies wrappers so the FIRST one in the list is the OUTERMOST (runs first).
func chain(h http.Handler, m ...middleware) http.Handler {
	for i := len(m) - 1; i >= 0; i-- {
		h = m[i](h)
	}
	return h
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /v1/health", app.health)
	mux.HandleFunc("GET /v1/dishes", app.listDishes)
	mux.HandleFunc("GET /v1/dishes/{id}", app.showDish)

	mux.HandleFunc("POST /v1/orders", app.createOrder)
	mux.HandleFunc("GET /v1/orders", app.listOrders)
	mux.HandleFunc("GET /v1/orders/{id}", app.showOrder)

	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

	// Wrapper order, outermost first (request goes down the list, response comes back up):
	//  1 recoverPanic  - must be outermost so it catches a panic in any wrapper below it
	//  2 requestID     - the log line and error responses both need the id
	//  3 logRequest    - records every request, including ones later wrappers reject
	//  4 secureHeaders - cheap, unconditional, must run before anything writes
	//  5 enableCORS    - answers preflights before routing
	return chain(mux,
		app.recoverPanic,
		app.requestID,
		app.logRequest,
		app.secureHeaders,
		app.enableCORS,
	)
}
