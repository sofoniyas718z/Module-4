package main

import (
	"errors"
	"net/http"

	"github.com/sofoniyas718z/Module-4/internal/order"
)

func (app *application) showOrder(w http.ResponseWriter, r *http.Request) {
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

	status := order.Status(qs.Get("status"))
	area := qs.Get("area")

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
