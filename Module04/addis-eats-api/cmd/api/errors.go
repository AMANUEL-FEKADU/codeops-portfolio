package main

import (
	"errors"
	"net/http"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/delivery"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/menu"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/order"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/user"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/validator"
)

// handleError is the single door turning domain errors into HTTP status codes (Day 58 & 72).
func (app *application) handleError(w http.ResponseWriter, err error) {
	var vErr *validator.Error
	switch {
	case errors.As(err, &vErr):
		app.failedValidation(w, vErr.Fields)
	case errors.Is(err, menu.ErrNotFound), errors.Is(err, order.ErrNotFound), errors.Is(err, user.ErrNotFound):
		app.notFound(w, "the requested resource was not found")
	case errors.Is(err, delivery.ErrUnservedArea):
		app.failedValidation(w, map[string]string{"area": "must be a served delivery area"})
	case errors.Is(err, order.ErrStale):
		app.failedValidation(w, map[string]string{"status": err.Error()})
	default:
		app.serverError(w, err)
	}
}

func (app *application) badRequest(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusBadRequest, msg)
}

func (app *application) notFound(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusNotFound, msg)
}

func (app *application) invalidCredentials(w http.ResponseWriter) {
	writeError(w, http.StatusUnauthorized, "invalid credentials")
}

func (app *application) invalidToken(w http.ResponseWriter) {
	writeError(w, http.StatusUnauthorized, "invalid or missing token")
}

func (app *application) forbidden(w http.ResponseWriter) {
	writeError(w, http.StatusForbidden, "you do not have permission to access this route")
}

func (app *application) failedValidation(w http.ResponseWriter, fields map[string]string) {
	writeJSON(w, http.StatusUnprocessableEntity, envelope{
		"error": map[string]any{
			"message":    "the request was not valid",
			"fields":     fields,
			"request_id": w.Header().Get("X-Request-Id"),
		},
	})
}

func (app *application) serverError(w http.ResponseWriter, err error) {
	app.logger.Printf("internal server error: request_id=%s err=%v", w.Header().Get("X-Request-Id"), err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}
