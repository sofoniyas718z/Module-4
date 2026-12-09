package auth

import (
	"testing"
	"time"

	"github.com/sofoniyas718z/Module-4/internal/user"
)

func TestGenerateAndParseAccessToken(t *testing.T) {
	manager := NewTokenManager(
		"test-secret-key",
		"addis-eats",
		"addis-eats-api",
		15*time.Minute,
	)

	u := user.User{
		ID:   "user-1",
		Role: user.RoleCustomer,
	}

	tokenString, err := manager.GenerateAccessToken(u)
	if err != nil {
		t.Fatal(err)
	}

	claims, err := manager.ParseAccessToken(tokenString)
	if err != nil {
		t.Fatal(err)
	}

	if claims.Subject != u.ID {
		t.Fatalf("expected subject %q, got %q", u.ID, claims.Subject)
	}

	if claims.Role != u.Role {
		t.Fatalf("expected role %q, got %q", u.Role, claims.Role)
	}
}

func TestRejectTokenWithWrongSecret(t *testing.T) {
	manager := NewTokenManager(
		"correct-secret",
		"addis-eats",
		"addis-eats-api",
		15*time.Minute,
	)

	wrongManager := NewTokenManager(
		"wrong-secret",
		"addis-eats",
		"addis-eats-api",
		15*time.Minute,
	)

	tokenString, err := wrongManager.GenerateAccessToken(user.User{
		ID:   "user-1",
		Role: user.RoleCustomer,
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = manager.ParseAccessToken(tokenString)
	if err == nil {
		t.Fatal("expected token signed with wrong secret to be rejected")
	}
}
func TestRefreshTokenSingleUse(t *testing.T) {
	store := NewRefreshStore()

	token, err := store.Create("user-1")
	if err != nil {
		t.Fatal(err)
	}

	userID, ok := store.Consume(token)
	if !ok {
		t.Fatal("first refresh token use should succeed")
	}

	if userID != "user-1" {
		t.Fatalf("expected user-1, got %s", userID)
	}

	_, ok = store.Consume(token)
	if ok {
		t.Fatal("refresh token should not be reusable")
	}
}
