package main

import (
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/sofoniyas718z/Module-4/internal/auth"
	"github.com/sofoniyas718z/Module-4/internal/menu"
	"github.com/sofoniyas718z/Module-4/internal/order"
	"github.com/sofoniyas718z/Module-4/internal/user"
)

func TestOrderAuthorizationPolicies(t *testing.T) {
	app := &application{}

	o := &order.Order{
		ID:        "order-1",
		UserID:    "user-1",
		CourierID: "user-2",
		Status:    order.StatusPending,
		Items: []menu.Dish{
			{ID: "d1", RestaurantID: "user-3"},
		},
	}

	tests := []struct {
		name      string
		claims    *auth.Claims
		canView   bool
		canModify bool
		canCancel bool
	}{
		{
			name:      "customer owns order",
			claims:    &auth.Claims{Role: user.RoleCustomer, RegisteredClaims: jwtClaims("user-1")},
			canView:   true,
			canModify: true,
			canCancel: true,
		},
		{
			name:   "different customer",
			claims: &auth.Claims{Role: user.RoleCustomer, RegisteredClaims: jwtClaims("user-4")},
		},
		{
			name:      "assigned courier",
			claims:    &auth.Claims{Role: user.RoleCourier, RegisteredClaims: jwtClaims("user-2")},
			canView:   true,
			canModify: true,
		},
		{
			name:   "unassigned courier",
			claims: &auth.Claims{Role: user.RoleCourier, RegisteredClaims: jwtClaims("user-4")},
		},
		{
			name:      "restaurant owns dish",
			claims:    &auth.Claims{Role: user.RoleRestaurant, RegisteredClaims: jwtClaims("user-3")},
			canView:   true,
			canModify: true,
			canCancel: true,
		},
		{
			name:   "different restaurant",
			claims: &auth.Claims{Role: user.RoleRestaurant, RegisteredClaims: jwtClaims("user-4")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := app.canView(tt.claims, o); got != tt.canView {
				t.Errorf("canView() = %v, want %v", got, tt.canView)
			}

			if got := app.canModify(tt.claims, o); got != tt.canModify {
				t.Errorf("canModify() = %v, want %v", got, tt.canModify)
			}

			if got := app.canCancel(tt.claims, o); got != tt.canCancel {
				t.Errorf("canCancel() = %v, want %v", got, tt.canCancel)
			}
		})
	}
}

func jwtClaims(subject string) jwt.RegisteredClaims {
	return jwt.RegisteredClaims{Subject: subject}
}
