package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/sofoniyas718z/Module-4/internal/menu"
	"github.com/sofoniyas718z/Module-4/internal/order"
)

type createOrderRequest struct {
	Area    string   `json:"area"`
	Phone   string   `json:"phone"`
	DishIDs []string `json:"dish_ids"`
}

func (app *application) healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, envelope{
		"data": map[string]string{
			"status": "available",
		},
	})
}

func (app *application) listMenu(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()

	fasting, err := readBool(qs, "fasting")
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}

	var fastingFilter *bool

	if qs.Has("fasting") {
		fastingFilter = &fasting
	}
	sort, err := readSort(qs)
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}

	page, err := readInt(qs, "page", 1)
	if err != nil || page < 1 {
		app.badRequest(w, "page must be an integer greater than 0")
		return
	}

	limit, err := readInt(qs, "limit", 20)
	if err != nil || limit < 1 {
		app.badRequest(w, "limit must be an integer greater than 0")
		return
	}

	if limit > 100 {
		limit = 100
	}

	query := menu.Query{
		Fasting: fastingFilter,
		Sort:    sort,
	}

	dishes, total, err := app.dishes.Page(query, page, limit)
	if err != nil {
		app.serverError(w, err)
		return
	}

	pages := (total + limit - 1) / limit

	response := envelope{
		"data": dishes,
		"meta": map[string]int{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": pages,
		},
	}

	body, err := json.Marshal(response)
	if err != nil {
		app.serverError(w, err)
		return
	}

	hash := sha256.Sum256(body)
	etag := `"` + hex.EncodeToString(hash[:]) + `"`

	w.Header().Set("Cache-Control", "public, max-age=60")
	w.Header().Set("ETag", etag)

	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(body)
}

func (app *application) showDish(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "dish not found")
		return
	}

	dish, err := app.dishes.ByID(id)

	if errors.Is(err, menu.ErrNotFound) {
		app.notFound(w, "dish not found")
		return
	}

	if err != nil {
		app.serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{
		"data": dish,
	})
}
func (app *application) createOrder(w http.ResponseWriter, r *http.Request) {
	var input createOrderRequest

	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	err := dec.Decode(&input)
	if err != nil {
		app.badRequest(w, "invalid request body")
		return
	}

	if len(input.DishIDs) == 0 {
		app.badRequest(w, "order must contain at least one dish")
		return
	}

	items := make([]menu.Dish, 0, len(input.DishIDs))

	for _, id := range input.DishIDs {
		dish, err := app.dishes.ByID(id)

		if errors.Is(err, menu.ErrNotFound) {
			app.badRequest(w, "unknown dish ID: "+id)
			return
		}

		if err != nil {
			app.serverError(w, err)
			return
		}

		items = append(items, dish)
	}

	o := order.New(input.Area, input.Phone, items)

	total, err := o.TotalSantim()
	if err != nil {
		app.badRequest(w, "invalid delivery area")
		return
	}

	o.Total = total

	err = app.orders.Create(&o)
	if err != nil {
		app.serverError(w, err)
		return
	}

	w.Header().Set("Location", "/orders/"+o.ID)

	writeJSON(w, http.StatusCreated, envelope{
		"data": o,
	})
}
