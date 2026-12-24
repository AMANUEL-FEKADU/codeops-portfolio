package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/user"
)

// A new order must reach delivered, and the wrong method must be 405.
func TestFullLifecycle(t *testing.T) {
	app := newTestApp(t)
	h := app.routes()
	token := func(id string, role user.Role) string {
		tok, err := app.auth.NewAccessToken(user.User{ID: id, Role: role})
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	call := func(want int, method, path, tok, body string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+tok)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		if rec.Code != want {
			t.Fatalf("%s %s = %d, want %d: %s", method, path, rec.Code, want, rec.Body)
		}
		return rec
	}
	cust := token("u-almaz", user.RoleCustomer)
	rest := token("u-kategna", user.RoleRestaurant)
	cour := token("u-dawit", user.RoleCourier)

	path := call(http.StatusCreated, "POST", "/v1/orders", cust,
		`{"area":"Bole","items":[{"dish_id":"d-1","quantity":1}]}`).Header().Get("Location")
	call(200, "PATCH", path, rest, `{"status":"accepted"}`)
	call(200, "PATCH", path, rest, `{"status":"preparing"}`)
	call(200, "PATCH", path, cour, `{"status":"on_the_way"}`)
	call(200, "PATCH", path, cour, `{"status":"delivered"}`)
	call(405, "DELETE", "/v1/dishes", cust, "")
}
