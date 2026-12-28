package main

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/sofoniyas718z/Module-4/internal/validator"
)

func loggerFrom(r *http.Request) *slog.Logger {
	logger, ok := r.Context().Value(requestLoggerKey).(*slog.Logger)
	if !ok {
		return slog.Default()
	}

	return logger
}

func requestIDFrom(r *http.Request) string {
	requestID, ok := r.Context().Value(requestIDKey).(string)
	if !ok {
		return ""
	}

	return requestID
}

func (app *application) handleError(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	message string,
	fields []*validator.ValidationError,
	err error,
) {
	if status >= http.StatusInternalServerError {
		loggerFrom(r).Error(
			"server error",
			"error", err,
			"stack", string(debug.Stack()),
			"request_id", requestIDFrom(r),
		)

		message = "internal error"
	}

	response := envelope{
		"error": map[string]any{
			"message": message,
		},
	}

	if len(fields) > 0 {
		response["error"].(map[string]any)["fields"] = fields
	}

	if status >= http.StatusInternalServerError {
		response["request_id"] = requestIDFrom(r)
	}

	writeJSON(w, status, response)
}
