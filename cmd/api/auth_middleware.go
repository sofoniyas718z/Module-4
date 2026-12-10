package main

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/sofoniyas718z/Module-4/internal/user"
)

const (
	userIDKey     contextKey = "userID"
	userRoleKey   contextKey = "userRole"
	userClaimsKey contextKey = "userClaims"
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
		ctx = context.WithValue(ctx, userClaimsKey, claims)

		if logger, ok := ctx.Value(requestLoggerKey).(*slog.Logger); ok {
			ctx = context.WithValue(ctx, requestLoggerKey, logger.With("user_id", claims.Subject))
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
func (app *application) authed(next http.Handler) http.Handler {
	return app.requireAuth(next)
}

func (app *application) role(next http.Handler, allowedRoles ...user.Role) http.Handler {
	return app.requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role, ok := r.Context().Value(userRoleKey).(user.Role)
		if !ok {
			writeJSON(w, http.StatusForbidden, map[string]string{
				"error": "insufficient permissions",
			})
			return
		}

		for _, allowedRole := range allowedRoles {
			if role == allowedRole {
				next.ServeHTTP(w, r)
				return
			}
		}

		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": "insufficient permissions",
		})
	}))
}
