package main

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/sofoniyas718z/Module-4/internal/menu"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}

func (app *application) healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "available",
	})
}

func (app *application) listMenu(w http.ResponseWriter, r *http.Request) {
	dishes := app.dishes.All()

	writeJSON(w, http.StatusOK, dishes)
}

func (app *application) showDish(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	dish, err := app.dishes.ByID(id)

	if errors.Is(err, menu.ErrNotFound) {
		writeError(w, http.StatusNotFound, "dish not found")
		return
	}

	if err != nil {
		app.logger.Printf("error retrieving dish: %v", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, dish)
}
