package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/sofoniyas718z/Module-4/internal/validator"
)

type envelope map[string]any

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func readString(qs url.Values, key string) string {
	return strings.TrimSpace(qs.Get(key))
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

func (app *application) rateLimitExceeded(w http.ResponseWriter, r *http.Request, retryAfter int) {
	w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
	w.Header().Set("X-RateLimit-Limit", "2")
	w.Header().Set("X-RateLimit-Remaining", "0")

	logger := app.logger

	if requestLogger, ok := r.Context().Value(requestLoggerKey).(*slog.Logger); ok {
		logger = requestLogger
	}

	logger.Warn("rate limit exceeded", "method", r.Method, "path", r.URL.Path)

	writeJSON(w, http.StatusTooManyRequests, envelope{
		"error": map[string]string{
			"message": "rate limit exceeded",
		},
	})
}

func (app *application) serverError(w http.ResponseWriter, r *http.Request, err error) {
	logger := app.logger

	if requestLogger, ok := r.Context().Value(requestLoggerKey).(*slog.Logger); ok {
		logger = requestLogger
	}

	logger.Error("server error", "error", err)

	writeJSON(w, http.StatusInternalServerError, envelope{
		"error": map[string]string{
			"message": "internal server error",
		},
	})
}

func readBool(qs url.Values, key string) (bool, error) {
	value := qs.Get(key)

	if value == "" {
		return false, nil
	}

	b, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean", key)
	}

	return b, nil
}

func readSort(qs url.Values, allowedValues ...string) (string, error) {
	value := qs.Get("sort")

	if value == "" {
		return "", nil
	}

	for _, allowed := range allowedValues {
		if value == allowed {
			return value, nil
		}
	}

	return "", fmt.Errorf("invalid sort value: %s", value)
}
func readID(r *http.Request) (string, error) {
	id := r.PathValue("id")

	if id == "" || len(id) > 32 {
		return "", fmt.Errorf("invalid ID")
	}

	for _, char := range id {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '-') {
			return "", fmt.Errorf("invalid ID")
		}
	}

	return id, nil
}

func readInt(qs url.Values, key string, defaultValue int) (int, error) {
	value := qs.Get(key)

	if value == "" {
		return defaultValue, nil
	}

	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", key)
	}

	return n, nil
}
func (app *application) failedValidation(w http.ResponseWriter, errors []*validator.ValidationError) {
	writeJSON(w, http.StatusUnprocessableEntity, envelope{
		"error": map[string]any{
			"message": "validation failed",
			"fields":  errors,
		},
	})
}
