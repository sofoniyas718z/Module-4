package main

import (
	"errors"
	"io"
	"net/http"
	"os"

	"github.com/sofoniyas718z/Module-4/internal/menu"
	"github.com/sofoniyas718z/Module-4/internal/upload"
)

// UploadDishImage godoc
// @Summary Upload a dish image
// @Description Upload or replace a restaurant dish image.
// @Tags Dishes
// @Accept multipart/form-data
// @Produce json
// @Param id path string true "Dish ID"
// @Param image formData file true "Image file"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 413 {object} map[string]interface{}
// @Failure 422 {object} map[string]interface{}
// @Security BearerAuth
// @Router /dishes/{id}/image [post]
func (app *application) uploadDishImage(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, r, "dish not found")
		return
	}

	dish, err := app.dishes.ByID(id)
	if errors.Is(err, menu.ErrNotFound) {
		app.notFound(w, r, "dish not found")
		return
	}

	if err != nil {
		app.serverError(w, r, err)
		return
	}

	userID, ok := r.Context().Value(userIDKey).(string)
	if !ok || dish.RestaurantID != userID {
		app.notFound(w, r, "dish not found")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, app.maxUploadBytes)

	err = r.ParseMultipartForm(2 << 20)
	if err != nil {
		var maxBytesErr *http.MaxBytesError

		if errors.As(err, &maxBytesErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{
				"error": "file exceeds maximum upload size",
			})
			return
		}

		app.badRequest(w, r, "invalid multipart form")
		return
	}

	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		app.badRequest(w, r, "image file is required")
		return
	}
	defer file.Close()

	key, contentType, v, err := upload.Validate(file)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	if !v.Valid() {
		app.failedValidation(w, r, v.Errors)
		return
	}

	if err := app.files.Save(r.Context(), key, file); err != nil {
		app.serverError(w, r, err)
		return
	}

	updatedDish, err := app.dishImages.UpdateImage(id, key, contentType)
	if err != nil {
		app.files.Delete(r.Context(), key)

		if errors.Is(err, menu.ErrNotFound) {
			app.notFound(w, r, "dish not found")
			return
		}

		app.serverError(w, r, err)
		return
	}

	if dish.ImageKey != "" {
		if err := app.files.Delete(r.Context(), dish.ImageKey); err != nil {
			app.logger.Error("failed to delete previous dish image",
				"dish_id", id,
				"image_key", dish.ImageKey,
				"error", err,
			)
		}
	}

	app.logger.Info("dish image uploaded",
		"dish_id", id,
		"image_key", key,
		"content_type", contentType,
	)

	writeJSON(w, http.StatusOK, envelope{
		"data": updatedDish,
	})
}

// ShowDishImage godoc
// @Summary Get a dish image
// @Description Retrieve a dish image by dish ID.
// @Tags Dishes
// @Produce image/jpeg
// @Produce image/png
// @Produce image/webp
// @Param id path string true "Dish ID"
// @Success 200 {file} file
// @Failure 404 {object} map[string]interface{}
// @Router /dishes/{id}/image [get]
func (app *application) showDishImage(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, r, "dish not found")
		return
	}

	dish, err := app.dishes.ByID(id)
	if errors.Is(err, menu.ErrNotFound) {
		app.notFound(w, r, "dish not found")
		return
	}

	if err != nil {
		app.serverError(w, r, err)
		return
	}

	if dish.ImageKey == "" || dish.ImageType == "" {
		app.notFound(w, r, "dish image not found")
		return
	}

	file, err := app.files.Open(r.Context(), dish.ImageKey)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			app.notFound(w, r, "dish image not found")
			return
		}

		app.serverError(w, r, err)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", dish.ImageType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=86400")

	if _, err := io.Copy(w, file); err != nil {
		app.logger.Error("failed to serve dish image",
			"dish_id", id,
			"error", err,
		)
	}
}
