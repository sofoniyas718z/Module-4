package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func withRequestID(req *http.Request, requestID string) *http.Request {
	ctx := context.WithValue(req.Context(), requestIDKey, requestID)
	return req.WithContext(ctx)
}

func TestHandleErrorInternalServerError(t *testing.T) {
	app := &application{}

	req := httptest.NewRequest(http.MethodGet, "/v1/dishes", nil)
	req = withRequestID(req, "test-request-123")

	rec := httptest.NewRecorder()

	app.handleError(
		rec,
		req,
		http.StatusInternalServerError,
		"database connection failed",
		nil,
		errors.New("sensitive database details"),
	)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}

	var response map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}

	errorData := response["error"].(map[string]any)

	if errorData["message"] != "internal error" {
		t.Errorf("expected generic error message, got %v", errorData["message"])
	}

	if response["request_id"] != "test-request-123" {
		t.Errorf("expected request ID test-request-123, got %v", response["request_id"])
	}

	if strings.Contains(rec.Body.String(), "sensitive database details") {
		t.Error("internal error details should not be exposed")
	}
}

func TestHandleErrorBadRequest(t *testing.T) {
	app := &application{}

	req := httptest.NewRequest(http.MethodPost, "/v1/orders", nil)
	rec := httptest.NewRecorder()

	app.handleError(
		rec,
		req,
		http.StatusBadRequest,
		"invalid request body",
		nil,
		nil,
	)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	var response map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}

	errorData := response["error"].(map[string]any)

	if errorData["message"] != "invalid request body" {
		t.Errorf("unexpected error message: %v", errorData["message"])
	}
}
