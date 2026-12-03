package main

import (
	"encoding/json"
	"net/http"
)

type envelope map[string]any

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (app *application) badRequest(w http.ResponseWriter, message string) {
	writeJSON(w, http.StatusBadRequest, envelope{
		"error": map[string]string{
			"message": message,
		},
	})
}

func (app *application) notFound(w http.ResponseWriter, message string) {
	writeJSON(w, http.StatusNotFound, envelope{
		"error": map[string]string{
			"message": message,
		},
	})
}

func (app *application) serverError(w http.ResponseWriter, err error) {
	app.logger.Printf("server error: %v", err)

	writeJSON(w, http.StatusInternalServerError, envelope{
		"error": map[string]string{
			"message": "internal server error",
		},
	})
}
