package main

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/sofoniyas718z/Module-4/internal/auth"
	"github.com/sofoniyas718z/Module-4/internal/order"
	"github.com/sofoniyas718z/Module-4/internal/user"
)

// @Summary Get an order
// @Description Returns a single order by its ID.
// @Tags Orders
// @Produce json
// @Param id path string true "Order ID"
// @Success 200 {object} OrderResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /orders/{id} [get]
func (app *application) showOrder(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	id, err := readID(r)
	if err != nil {
		app.notFound(w, r, "order not found")
		return
	}

	o, err := app.orders.ByID(id)
	if errors.Is(err, order.ErrOrderNotFound) {
		app.notFound(w, r, "order not found")
		return
	}
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	claims, ok := r.Context().Value(userClaimsKey).(*auth.Claims)
	if !ok || !app.canView(claims, o) {
		app.notFound(w, r, "order not found")
		return
	}

	writeJSON(w, http.StatusOK, envelope{
		"data": o,
	})
}

// @Summary List orders
// @Description Returns all orders with optional filtering by status and delivery area.
// @Tags Orders
// @Produce json
// @Param status query string false "Filter by order status" Enums(pending,confirmed,preparing,completed,cancelled)
// @Param area query string false "Filter by delivery area"
// @Success 200 {object} ListOrdersResponse
// @Failure 400 {object} ErrorResponse
// @Router /orders [get]
func (app *application) listOrders(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(userClaimsKey).(*auth.Claims)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "authentication required",
		})
		return
	}

	qs := r.URL.Query()

	status := order.Status(readString(qs, "status"))
	area := readString(qs, "area")

	switch status {
	case "", order.StatusPending, order.StatusConfirmed,
		order.StatusPreparing, order.StatusCompleted,
		order.StatusCancelled:
	default:
		app.badRequest(w, r, "invalid order status")
		return
	}

	query := order.Query{
		Status: status,
		Area:   area,
	}

	switch claims.Role {
	case user.RoleCustomer:
		query.UserID = claims.Subject
	case user.RoleCourier:
		query.CourierID = claims.Subject
	case user.RoleRestaurant:
		query.RestaurantID = claims.Subject
	default:
		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": "insufficient permissions",
		})
		return
	}

	page, err := readInt(qs, "page", 1)
	if err != nil || page < 1 {
		app.badRequest(w, r, "page must be an integer greater than 0")
		return
	}

	limit, err := readInt(qs, "limit", 20)
	if err != nil || limit < 1 {
		app.badRequest(w, r, "limit must be an integer greater than 0")
		return
	}

	if limit > 100 {
		limit = 100
	}

	orders := order.Filter(app.orders.All(), query)
	total := len(orders)
	pages := (total + limit - 1) / limit

	start := total
	if page <= pages {
		start = (page - 1) * limit
	}
	end := start + limit
	if end > total {
		end = total
	}

	orders = orders[start:end]

	writeJSON(w, http.StatusOK, envelope{
		"data": orders,
		"meta": map[string]any{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": pages,
			"filters": map[string]string{
				"status": string(status),
				"area":   area,
			},
		},
	})
}

// @Summary Update order status
// @Description Updates the status of an existing order.
// @Tags Orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Order ID"
// @Param status body UpdateOrderStatusRequest true "New order status"
// @Success 200 {object} OrderResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /orders/{id} [patch]
func (app *application) updateOrderStatus(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, r, "order not found")
		return
	}

	o, err := app.orders.ByID(id)
	if errors.Is(err, order.ErrOrderNotFound) {
		app.notFound(w, r, "order not found")
		return
	}
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	claims, ok := r.Context().Value(userClaimsKey).(*auth.Claims)
	if !ok || !app.canModify(claims, o) {
		app.notFound(w, r, "order not found")
		return
	}

	var input UpdateOrderStatusRequest

	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&input); err != nil {
		app.badRequest(w, r, "invalid request body")
		return
	}

	if input.Status == nil {
		app.badRequest(w, r, "status is required")
		return
	}

	if *input.Status == order.StatusCancelled {
		if !app.canCancel(claims, o) {
			writeJSON(w, http.StatusForbidden, map[string]string{
				"error": "insufficient permissions",
			})
			return
		}
	} else if claims.Role == user.RoleCustomer {
		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": "customers can only cancel orders",
		})
		return
	}

	switch *input.Status {
	case order.StatusPending, order.StatusConfirmed,
		order.StatusPreparing, order.StatusCompleted,
		order.StatusCancelled:
	default:
		app.badRequest(w, r, "invalid order status")
		return
	}

	updated, err := app.orders.UpdateStatus(id, *input.Status)

	if errors.Is(err, order.ErrOrderNotFound) {
		app.notFound(w, r, "order not found")
		return
	}

	if errors.Is(err, order.ErrInvalidStatusTransition) {
		writeJSON(w, http.StatusConflict, envelope{
			"error": map[string]string{
				"message": "invalid order status transition",
			},
		})
		return
	}

	if err != nil {
		app.serverError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{
		"data": updated,
	})
}
