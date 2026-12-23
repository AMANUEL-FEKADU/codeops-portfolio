package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/menu"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/validator"
)

type createDishRequest struct {
	Name        string `json:"name"`
	PriceSantim int    `json:"price_santim"`
	IsFasting   bool   `json:"is_fasting"`
}

func (in createDishRequest) Validate(v *validator.Validator) {
	v.Check(in.Name != "", "name", "must be provided")
	v.Check(len([]rune(in.Name)) <= 80, "name", "must not exceed 80 characters")
	v.Check(in.PriceSantim > 0, "price_santim", "must be greater than zero")
	v.Check(in.PriceSantim <= menu.MaxDishPriceSantim, "price_santim", "must not exceed 5,000.00 ETB")
	v.Check(in.PriceSantim%25 == 0, "price_santim", "must be a multiple of 25 santim")
}

// patchDishRequest uses pointer fields so omitted values stay untouched (Day 57 & 73).
type patchDishRequest struct {
	Name        *string `json:"name"`
	PriceSantim *int    `json:"price_santim"`
	IsFasting   *bool   `json:"is_fasting"`
	IsAvailable *bool   `json:"is_available"`
}

func (in patchDishRequest) Validate(v *validator.Validator) {
	if in.Name != nil {
		v.Check(*in.Name != "", "name", "must not be empty")
		v.Check(len([]rune(*in.Name)) <= 80, "name", "must not exceed 80 characters")
	}
	if in.PriceSantim != nil {
		v.Check(*in.PriceSantim > 0, "price_santim", "must be greater than zero")
		v.Check(*in.PriceSantim <= menu.MaxDishPriceSantim, "price_santim", "must not exceed 5,000.00 ETB")
		v.Check(*in.PriceSantim%25 == 0, "price_santim", "must be a multiple of 25 santim")
	}
}

func (app *application) listDishes(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	v := validator.New()

	f := menu.Filter{
		IsFasting: readOptionalBool(qs, "fasting", v),
		Available: readOptionalBool(qs, "available", v),
		Sort:      readSort(qs, menu.SortFields, "name", v),
	}
	page := readInt(qs, "page", 1, v)
	limit := clamp(readInt(qs, "limit", 20, v), 1, 100)
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	dishes, total, err := app.dishes.Page(r.Context(), f, page, limit)
	if err != nil {
		app.handleError(w, err)
		return
	}

	payload := envelope{
		"data": dishes,
		"meta": pageMeta(page, limit, total),
	}
	if raw, err := json.Marshal(payload); err == nil {
		sum := sha256.Sum256(raw)
		etag := `"` + hex.EncodeToString(sum[:8]) + `"`
		w.Header().Set("Cache-Control", "public, max-age=60")
		w.Header().Set("ETag", etag)
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}
	writeJSON(w, http.StatusOK, payload)
}

func (app *application) showDish(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "dish not found")
		return
	}

	d, err := app.dishes.ByID(r.Context(), id)
	if err != nil {
		app.handleError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=60")
	writeJSON(w, http.StatusOK, envelope{"data": d})
}

// createDish follows the Day 72 six-step write shape: decode, validate, identify, construct, persist, respond.
func (app *application) createDish(w http.ResponseWriter, r *http.Request) {
	var in createDishRequest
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
	d, err := menu.NewDish(claims.Sub, in.Name, in.PriceSantim, in.IsFasting)
	if err != nil {
		app.handleError(w, err)
		return
	}

	if err := app.dishes.Create(r.Context(), d); err != nil {
		app.handleError(w, err)
		return
	}

	w.Header().Set("Location", "/v1/dishes/"+d.ID)
	writeJSON(w, http.StatusCreated, envelope{"data": d})
}

func (app *application) updateDish(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "dish not found")
		return
	}

	var in patchDishRequest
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

	d, err := app.dishes.ByID(r.Context(), id)
	if err != nil {
		app.handleError(w, err)
		return
	}

	claims := claimsFrom(r)
	if !app.canModifyDish(claims, d) {
		app.notFound(w, "dish not found")
		return
	}

	if in.Name != nil {
		d.Name = *in.Name
	}
	if in.PriceSantim != nil {
		d.PriceSantim = *in.PriceSantim
	}
	if in.IsFasting != nil {
		d.IsFasting = *in.IsFasting
	}
	if in.IsAvailable != nil {
		d.IsAvailable = *in.IsAvailable
	}

	if err := app.dishes.Update(r.Context(), d); err != nil {
		app.handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{"data": d})
}
