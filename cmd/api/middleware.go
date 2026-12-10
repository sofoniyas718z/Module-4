package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type contextKey string

const requestIDKey contextKey = "requestID"
const requestLoggerKey contextKey = "requestLogger"

func (app *application) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var id [16]byte

		if _, err := rand.Read(id[:]); err != nil {
			app.serverError(w, r, err)
			return
		}

		requestID := hex.EncodeToString(id[:])

		ctx := context.WithValue(r.Context(), requestIDKey, requestID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (app *application) logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Context().Value(requestIDKey).(string)

		logger := app.logger.With("request_id", requestID)

		ctx := context.WithValue(r.Context(), requestLoggerKey, logger)

		r = r.WithContext(ctx)

		logger.Info("request received",
			"method", r.Method,
			"uri", r.URL.RequestURI(),
		)

		next.ServeHTTP(w, r)
	})
}

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "deny")
		w.Header().Set("Referrer-Policy", "no-referrer")

		next.ServeHTTP(w, r)
	})
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		w.Header().Set("Vary", "Origin")
		if origin == "http://localhost:3000" {
			w.Header().Set("Access-Control-Allow-Origin", origin)

			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

type client struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type rateLimiter struct {
	mu      sync.Mutex
	clients map[string]*client
}

func newRateLimiter() *rateLimiter {
	rl := &rateLimiter{
		clients: make(map[string]*client),
	}

	go rl.cleanupOldClients()

	return rl
}

func clientKey(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
}

func (rl *rateLimiter) getClient(key string, limit rate.Limit, burst int) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	c, exists := rl.clients[key]

	if !exists {
		limiter := rate.NewLimiter(limit, burst)

		rl.clients[key] = &client{
			limiter:  limiter,
			lastSeen: time.Now(),
		}

		return limiter
	}

	c.lastSeen = time.Now()

	return c.limiter
}

func (rl *rateLimiter) cleanupOldClients() {
	for {
		time.Sleep(5 * time.Minute)

		now := time.Now()

		rl.mu.Lock()

		for key, c := range rl.clients {
			if now.Sub(c.lastSeen) > 30*time.Minute {
				delete(rl.clients, key)
			}
		}

		rl.mu.Unlock()
	}
}
func (app *application) rateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := clientKey(r)
		limiter := app.limiter.getClient(key, rate.Limit(2), 4)

		if !limiter.Allow() {
			w.Header().Set("Retry-After", "1")
			w.Header().Set("X-RateLimit-Limit", "2")
			w.Header().Set("X-RateLimit-Remaining", "0")

			app.rateLimitExceeded(w, r, 1)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (app *application) loginRateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := "login:" + clientKey(r)
		limiter := app.limiter.getClient(key, rate.Limit(5.0/60.0), 5)

		if !limiter.Allow() {
			w.Header().Set("Retry-After", "12")
			w.Header().Set("X-RateLimit-Limit", "5")
			w.Header().Set("X-RateLimit-Remaining", "0")

			writeJSON(w, http.StatusTooManyRequests, envelope{
				"error": map[string]string{
					"message": "too many login attempts",
				},
			})

			app.logger.Warn("login rate limit exceeded", "ip", clientKey(r))
			return
		}

		next.ServeHTTP(w, r)
	})
}
