package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/auth"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/jobs"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/menu"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/notify"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/order"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/storage"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/stream"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/user"
)

func newTestApp(t *testing.T) *application {
	t.Helper()
	tokenAuth, err := auth.New("test-secret-for-httptest-only")
	if err != nil {
		t.Fatalf("auth.New: %v", err)
	}
	files, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatalf("storage.NewLocal: %v", err)
	}
	dummy, err := user.HashPassword("dummy-hash")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	users := user.NewMemoryStore()
	dishes := menu.NewMemoryStore()
	orders := order.NewMemoryStore()
	ctx := context.Background()

	if err := user.Seed(ctx, users); err != nil {
		t.Fatalf("seed users: %v", err)
	}
	if err := menu.Seed(ctx, dishes); err != nil {
		t.Fatalf("seed dishes: %v", err)
	}
	if err := order.Seed(ctx, orders); err != nil {
		t.Fatalf("seed orders: %v", err)
	}

	return &application{
		cfg: config{
			Env:            "development",
			JWTSecret:      "test-secret-for-httptest-only",
			AllowedOrigins: []string{"http://localhost:3000"},
			MaxUploadBytes: defaultMaxUploadBytes,
		},
		logger:  log.New(io.Discard, "", 0),
		auth:    tokenAuth,
		users:   users,
		refresh: auth.NewMemoryRefreshStore(),
		dishes:  dishes,
		orders:  orders,
		files:   files,
		global:  newClientLimiter(100, 100),
		loginRL: newClientLimiter(100, 100),
		dummy:   dummy,

		notifier:  notify.Log{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))},
		pool:      jobs.New(1, 10, slog.New(slog.NewTextHandler(io.Discard, nil))),
		hub:       stream.NewHub(),
		tickets:   auth.NewTickets(),
		courierID: "u-dawit",
	}
}

// TestCreateOrderAndAuthMatrix verifies wiring end-to-end with httptest (Day 72 & 73).
func TestCreateOrderAndAuthMatrix(t *testing.T) {
	app := newTestApp(t)
	handler := app.routes()

	customerToken, err := app.auth.NewAccessToken(user.User{ID: "u-almaz", Role: user.RoleCustomer})
	if err != nil {
		t.Fatalf("NewAccessToken: %v", err)
	}
	restaurantToken, err := app.auth.NewAccessToken(user.User{ID: "u-kategna", Role: user.RoleRestaurant})
	if err != nil {
		t.Fatalf("NewAccessToken: %v", err)
	}

	// 1. Public route works with no token.
	req := httptest.NewRequest(http.MethodGet, "/v1/dishes?fasting=true&limit=5", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/dishes status = %d, want 200", rec.Code)
	}

	// 2. Protected route without token returns 401.
	req = httptest.NewRequest(http.MethodGet, "/v1/orders", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /v1/orders without token = %d, want 401", rec.Code)
	}

	// 3. Valid order created by customer returns 201 and server-computed total.
	body := `{"area":"Bole","items":[{"dish_id":"d-1","quantity":2}]}`
	req = httptest.NewRequest(http.MethodPost, "/v1/orders", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer "+customerToken)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /v1/orders = %d (%s), want 201", rec.Code, rec.Body.String())
	}

	var resp struct {
		Data order.Order `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.Data.TotalSantim != 41850 {
		t.Errorf("total_santim = %d, want 41850", resp.Data.TotalSantim)
	}

	// 4. Cross-restaurant dish edit returns 404 (not 403).
	patchBody := `{"price_santim":15000}`
	req = httptest.NewRequest(http.MethodPatch, "/v1/dishes/d-7", bytes.NewBufferString(patchBody))
	req.Header.Set("Authorization", "Bearer "+restaurantToken)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cross-owner PATCH /v1/dishes/d-7 = %d, want 404", rec.Code)
	}

	// 5. Illegal order transition returns 422 naming both states.
	illegal := `{"status":"cancelled"}`
	req = httptest.NewRequest(http.MethodPatch, "/v1/orders/o-seed-2", bytes.NewBufferString(illegal))
	req.Header.Set("Authorization", "Bearer "+customerToken)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("illegal PATCH /v1/orders/o-seed-2 = %d, want 422", rec.Code)
	}
}
