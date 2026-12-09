package main

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
)

const (
	userIDKey   contextKey = "userID"
	userRoleKey contextKey = "userRole"
)

func (app *application) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		parts := strings.SplitN(header, " ", 2)

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "missing or invalid authorization header",
			})
			return
		}

		tokenString := strings.TrimSpace(parts[1])
		if tokenString == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "missing or invalid authorization header",
			})
			return
		}

		claims, err := app.tokens.ParseAccessToken(tokenString)
		if err != nil {
			app.logger.Warn("access token validation failed", "error", err)
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "invalid or expired access token",
			})
			return
		}

		if claims.Subject == "" {
			app.logger.Warn("access token has empty subject")
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "invalid or expired access token",
			})
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, claims.Subject)
		ctx = context.WithValue(ctx, userRoleKey, claims.Role)

		if logger, ok := ctx.Value(requestLoggerKey).(*slog.Logger); ok {
			ctx = context.WithValue(ctx, requestLoggerKey, logger.With("user_id", claims.Subject))
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
