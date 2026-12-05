package main

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/sofoniyas718z/Module-4/internal/order"
)

func (app *application) showOrder(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Cache-Control", "no-store")
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "order not found")
		return
	}

	o, err := app.orders.ByID(id)
	if errors.Is(err, order.ErrOrderNotFound) {
		app.notFound(w, "order not found")
		return
	}

	if err != nil {
		app.serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{
		"data": o,
	})
}

func (app *application) listOrders(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()

	status := order.Status(readString(qs, "status"))
	area := readString(qs, "area")

	switch status {
	case "", order.StatusPending, order.StatusConfirmed,
		order.StatusPreparing, order.StatusCompleted,
		order.StatusCancelled:
	default:
		app.badRequest(w, "invalid order status")
		return
	}

	query := order.Query{
		Status: status,
		Area:   area,
	}

	orders := order.Filter(app.orders.All(), query)

	writeJSON(w, http.StatusOK, envelope{
		"data": orders,
		"meta": map[string]any{
			"count": len(orders),
			"filters": map[string]string{
				"status": string(status),
				"area":   area,
			},
		},
	})
}
func (app *application) updateOrderStatus(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "order not found")
		return
	}

	var input struct {
		Status *order.Status `json:"status"`
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&input); err != nil {
		app.badRequest(w, "invalid request body")
		return
	}

	if input.Status == nil {
		app.badRequest(w, "status is required")
		return
	}

	switch *input.Status {
	case order.StatusPending, order.StatusConfirmed, order.StatusPreparing, order.StatusCompleted, order.StatusCancelled:
	default:
		app.badRequest(w, "invalid order status")
		return
	}

	o, err := app.orders.UpdateStatus(id, *input.Status)

	if errors.Is(err, order.ErrOrderNotFound) {
		app.notFound(w, "order not found")
		return
	}

	if errors.Is(err, order.ErrInvalidStatusTransition) {
		writeJSON(w, http.StatusConflict, envelope{
			"error": map[string]string{
				"message": err.Error(),
			},
		})
		return
	}

	if err != nil {
		app.serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{
		"data": o,
	})
}
