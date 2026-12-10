package main

import (
	"bytes"
	"encoding/hex"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/time/rate"
)

func TestSecureHeaders(t *testing.T) {
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := secureHeaders(nextHandler)

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	handler.ServeHTTP(rr, req)

	headers := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "deny",
		"Referrer-Policy":        "no-referrer",
	}

	for header, want := range headers {
		if got := rr.Header().Get(header); got != want {
			t.Errorf("%s: want %q, got %q", header, want, got)
		}
	}
}

func TestEnableCORS(t *testing.T) {
	tests := []struct {
		name            string
		origin          string
		wantAllowOrigin string
	}{
		{
			name:            "allowed origin",
			origin:          "http://localhost:3000",
			wantAllowOrigin: "http://localhost:3000",
		},
		{
			name:            "disallowed origin",
			origin:          "http://evil.example",
			wantAllowOrigin: "",
		},
	}

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := enableCORS(nextHandler)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Origin", tt.origin)

			handler.ServeHTTP(rr, req)

			got := rr.Header().Get("Access-Control-Allow-Origin")

			if got != tt.wantAllowOrigin {
				t.Errorf("want %q, got %q", tt.wantAllowOrigin, got)
			}
		})
	}
}

func TestEnableCORSPreflight(t *testing.T) {
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("next handler should not be called for preflight requests")
	})

	handler := enableCORS(nextHandler)

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/v1/orders", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "POST")

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("want status %d, got %d", http.StatusNoContent, rr.Code)
	}

	headers := map[string]string{
		"Access-Control-Allow-Origin":  "http://localhost:3000",
		"Access-Control-Allow-Methods": "GET, POST, PATCH, OPTIONS",
		"Access-Control-Allow-Headers": "Content-Type, Authorization",
	}

	for header, want := range headers {
		if got := rr.Header().Get(header); got != want {
			t.Errorf("%s: want %q, got %q", header, want, got)
		}
	}
}
func TestRequestID(t *testing.T) {
	var firstID string
	var secondID string

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := r.Context().Value(requestIDKey).(string)

		if !ok {
			t.Error("request ID not found in context")
			return
		}

		if _, err := hex.DecodeString(id); err != nil {
			t.Errorf("request ID is not valid hexadecimal: %v", err)
		}

		if len(id) != 32 {
			t.Errorf("want request ID length 32, got %d", len(id))
		}

		if firstID == "" {
			firstID = id
		} else {
			secondID = id
		}
	})

	app := &application{}
	handler := app.requestID(nextHandler)

	for i := 0; i < 2; i++ {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)

		handler.ServeHTTP(rr, req)
	}

	if firstID == secondID {
		t.Error("expected different request IDs")
	}
}
func TestRequestLogger(t *testing.T) {
	var logOutput bytes.Buffer

	app := &application{
		logger: slog.New(slog.NewTextHandler(&logOutput, nil)),
	}

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger, ok := r.Context().Value(requestLoggerKey).(*slog.Logger)

		if !ok {
			t.Error("request logger not found in context")
			return
		}

		logger.Info("handler executed")
	})

	handler := app.requestID(app.logRequest(nextHandler))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/health", nil)

	handler.ServeHTTP(rr, req)

	output := logOutput.String()

	if !strings.Contains(output, "request_id=") {
		t.Error("expected logs to contain request ID")
	}

	if !strings.Contains(output, "handler executed") {
		t.Error("expected handler log message")
	}

	if strings.Count(output, "request_id=") != 2 {
		t.Error("expected both log entries to contain the request ID")
	}
}
func TestRateLimiterAllowsRequestsWithinLimit(t *testing.T) {
	rl := &rateLimiter{
		clients: make(map[string]*client),
	}

	limiter := rl.getClient("client-1", rate.Limit(5), 5)

	for i := 0; i < 5; i++ {
		if !limiter.Allow() {
			t.Fatalf("request %d should have been allowed", i+1)
		}
	}
}

func TestRateLimiterBlocksRequestsOverLimit(t *testing.T) {
	rl := &rateLimiter{
		clients: make(map[string]*client),
	}

	limiter := rl.getClient("client-1", rate.Limit(5), 5)

	for i := 0; i < 5; i++ {
		limiter.Allow()
	}

	if limiter.Allow() {
		t.Fatal("sixth request should have been blocked")
	}
}

func TestRateLimiterSeparatesClients(t *testing.T) {
	rl := &rateLimiter{
		clients: make(map[string]*client),
	}

	client1 := rl.getClient("client-1", rate.Limit(1), 1)
	client2 := rl.getClient("client-2", rate.Limit(1), 1)

	client1.Allow()

	if !client2.Allow() {
		t.Fatal("different clients should have independent limits")
	}
}

func TestClientKey(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "192.168.1.10:54321"

	got := clientKey(req)

	if got != "192.168.1.10" {
		t.Fatalf("expected 192.168.1.10, got %s", got)
	}
}
