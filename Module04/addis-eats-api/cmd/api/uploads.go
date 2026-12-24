package main

import (
	"io"
	"net/http"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/upload"
)

const multipartMemoryBudget int64 = 2 << 20 // 2 MB kept in RAM (Day 64)

// uploadDishImage is the chosen Day 73 advanced feature (Day 64 safe upload pipeline).
// uploadDishImage godoc
// @Summary Upload a dish image
// @Tags dishes
// @Security bearerAuth
// @Param id path string true "ID"
// @Param image formData file true "JPEG, PNG or WebP"
// @Success 200 {object} menu.Dish
// @Failure 400,401,403,404,422 {object} ErrorResponse
// @Router /v1/dishes/{id}/image [post]
func (app *application) uploadDishImage(w http.ResponseWriter, r *http.Request) {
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

	claims := claimsFrom(r)
	if !app.canModifyDish(claims, d) {
		app.notFound(w, "dish not found")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, app.cfg.MaxUploadBytes)
	if err := r.ParseMultipartForm(multipartMemoryBudget); err != nil {
		app.badRequest(w, "invalid or oversized upload")
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()

	file, _, err := r.FormFile("image")
	if err != nil {
		app.badRequest(w, "image field is required")
		return
	}
	defer file.Close()

	verified, err := upload.ValidateImage(file)
	if err != nil {
		app.handleError(w, err)
		return
	}

	// Write file first, update record second, clean up on failure, delete old last (Day 64).
	if err := app.files.Save(r.Context(), verified.Key, file); err != nil {
		app.serverError(w, err)
		return
	}

	oldKey, err := app.dishes.SetImage(r.Context(), d.ID, verified.Key, verified.ContentType)
	if err != nil {
		_ = app.files.Delete(r.Context(), verified.Key)
		app.handleError(w, err)
		return
	}

	if oldKey != "" {
		_ = app.files.Delete(r.Context(), oldKey)
	}

	updated, err := app.dishes.ByID(r.Context(), d.ID)
	if err != nil {
		app.handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{"data": updated})
}

// showDishImage godoc
// @Summary Fetch a dish image
// @Tags dishes
// @Param id path string true "ID"
// @Success 200 {file} binary
// @Failure 404 {object} ErrorResponse
// @Router /v1/dishes/{id}/image [get]
func (app *application) showDishImage(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "image not found")
		return
	}

	d, err := app.dishes.ByID(r.Context(), id)
	if err != nil || d.ImageKey == "" {
		app.notFound(w, "image not found")
		return
	}

	rc, err := app.files.Open(r.Context(), d.ImageKey)
	if err != nil {
		app.notFound(w, "image not found")
		return
	}
	defer rc.Close()

	w.Header().Set("Content-Type", d.ImageType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = io.Copy(w, rc)
}
