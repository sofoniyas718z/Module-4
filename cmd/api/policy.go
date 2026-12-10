package main

import (
	"github.com/sofoniyas718z/Module-4/internal/auth"
	"github.com/sofoniyas718z/Module-4/internal/order"
	"github.com/sofoniyas718z/Module-4/internal/user"
)

func (app *application) ownsDish(claims *auth.Claims, o *order.Order) bool {
	if claims == nil || o == nil {
		return false
	}

	for _, item := range o.Items {
		if item.RestaurantID == claims.Subject {
			return true
		}
	}

	return false
}

func (app *application) canView(claims *auth.Claims, o *order.Order) bool {
	if claims == nil || o == nil {
		return false
	}

	switch claims.Role {
	case user.RoleCustomer:
		return o.UserID == claims.Subject
	case user.RoleCourier:
		return o.CourierID == claims.Subject
	case user.RoleRestaurant:
		return app.ownsDish(claims, o)
	default:
		return false
	}
}

func (app *application) canModify(claims *auth.Claims, o *order.Order) bool {
	if claims == nil || o == nil {
		return false
	}

	switch claims.Role {
	case user.RoleCustomer:
		return o.UserID == claims.Subject && o.Status == order.StatusPending
	case user.RoleCourier:
		return o.CourierID == claims.Subject
	case user.RoleRestaurant:
		return app.ownsDish(claims, o) && o.Status == order.StatusPending
	default:
		return false
	}
}

func (app *application) canCancel(claims *auth.Claims, o *order.Order) bool {
	if claims == nil || o == nil || o.Status != order.StatusPending {
		return false
	}

	switch claims.Role {
	case user.RoleCustomer:
		return o.UserID == claims.Subject
	case user.RoleRestaurant:
		return app.ownsDish(claims, o)
	default:
		return false
	}
}
