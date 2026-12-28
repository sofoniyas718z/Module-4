package main

import (
	"encoding/json"
	"net/http"

	"github.com/sofoniyas718z/Module-4/internal/user"
)

type loginRequest struct {
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type AuthTokenResponse struct {
	AccessToken  string         `json:"access_token"`
	RefreshToken string         `json:"refresh_token"`
	ExpiresIn    int            `json:"expires_in"`
	User         AuthUserDetail `json:"user"`
}

type AuthUserDetail struct {
	ID    string `json:"id"`
	Phone string `json:"phone"`
	Role  string `json:"role"`
}

// @Summary Login
// @Description Authenticate a user using their phone number and password.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param credentials body loginRequest true "Login credentials"
// @Success 200 {object} AuthTokenResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} ErrorResponse
// @Router /auth/login [post]
func (app *application) login(w http.ResponseWriter, r *http.Request) {
	var input loginRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		app.badRequest(w, r, "invalid request body")
		return
	}

	u, ok := app.users.GetByPhone(input.Phone)

	if !ok {
		dummyUser, _ := app.users.GetByID("user-1")
		user.CheckPassword(input.Password, dummyUser.PasswordHash)

		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "invalid phone or password",
		})
		return
	}

	if !user.CheckPassword(input.Password, u.PasswordHash) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "invalid phone or password",
		})
		return
	}

	accessToken, err := app.tokens.GenerateAccessToken(u)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	refreshToken, err := app.refreshTokens.Create(u.ID)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"expires_in":    900,
		"user": map[string]string{
			"id":    u.ID,
			"phone": u.Phone,
			"role":  string(u.Role),
		},
	})
}

// @Summary Refresh access token
// @Description Exchange a valid refresh token for a new access token and refresh token.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param refresh body refreshRequest true "Refresh token"
// @Success 200 {object} AuthTokenResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} ErrorResponse
// @Router /auth/refresh [post]
func (app *application) refresh(w http.ResponseWriter, r *http.Request) {
	var input refreshRequest

	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		app.badRequest(w, r, "invalid request body")
		return
	}

	userID, ok := app.refreshTokens.Consume(input.RefreshToken)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "invalid refresh token",
		})
		return
	}

	u, ok := app.users.GetByID(userID)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "invalid refresh token",
		})
		return
	}

	accessToken, err := app.tokens.GenerateAccessToken(u)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	refreshToken, err := app.refreshTokens.Create(u.ID)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"expires_in":    900,
		"user": map[string]string{
			"id":    u.ID,
			"phone": u.Phone,
			"role":  string(u.Role),
		},
	})
}
