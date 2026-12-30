package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/sofoniyas718z/Module-4/internal/menu"
	"github.com/sofoniyas718z/Module-4/internal/notify"
	"github.com/sofoniyas718z/Module-4/internal/order"
	"github.com/sofoniyas718z/Module-4/internal/validator"
)

type createOrderRequest struct {
	Area    string   `json:"area"`
	DishIDs []string `json:"dish_ids"`
}

// @Summary Health check
// @Description Checks whether the API is running.
// @Tags Health
// @Produce json
// @Success 200 {object} HealthResponse
// @Router /health [get]
func (app *application) healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, envelope{
		"data": map[string]string{
			"status": "available",
		},
	})
}

// @Summary List dishes
// @Description Returns a paginated list of dishes with optional filtering and sorting.
// @Tags Dishes
// @Produce json
// @Param fasting query bool false "Filter dishes by fasting status"
// @Param sort query string false "Sort dishes by price or name" Enums(price,name)
// @Param page query int false "Page number" default(1) minimum(1)
// @Param limit query int false "Number of dishes per page" default(20) minimum(1) maximum(100)
// @Success 200 {object} ListDishesResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /dishes [get]
// @Success 304 {string} string "Not Modified"
func (app *application) listMenu(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()

	fasting, err := readBool(qs, "fasting")
	if err != nil {
		app.badRequest(w, r, err.Error())
		return
	}

	var fastingFilter *bool

	if qs.Has("fasting") {
		fastingFilter = &fasting
	}

	sort, err := readSort(qs, "price", "name")
	if err != nil {
		app.badRequest(w, r, err.Error())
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

	query := menu.Query{
		Fasting: fastingFilter,
		Sort:    sort,
	}

	dishes, total, err := app.dishes.Page(query, page, limit)
	if err != nil {
		app.serverError(w, r, err)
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
		app.serverError(w, r, err)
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

// @Summary Get a dish
// @Description Returns a single dish by its ID.
// @Tags Dishes
// @Produce json
// @Param id path string true "Dish ID"
// @Success 200 {object} DishResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /dishes/{id} [get]
func (app *application) showDish(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, r, "dish not found")
		return
	}

	dish, err := app.dishes.ByID(id)

	if errors.Is(err, menu.ErrNotFound) {
		app.notFound(w, r, "dish not found")
		return
	}

	if err != nil {
		app.serverError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{
		"data": dish,
	})
}

// @Summary Create an order
// @Description Creates a new food order for the authenticated customer.
// @Tags Orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param order body createOrderRequest true "Order details"
// @Success 201 {object} OrderResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 422 {object} map[string]interface{} "Validation failed"
// @Failure 500 {object} ErrorResponse
// @Router /orders [post]
func (app *application) createOrder(w http.ResponseWriter, r *http.Request) {
	var input createOrderRequest

	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	err := dec.Decode(&input)
	if err != nil {
		app.badRequest(w, r, "invalid request body")
		return
	}

	userID, ok := r.Context().Value(userIDKey).(string)
	if !ok || userID == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "authentication required",
		})
		return
	}

	u, ok := app.users.GetByID(userID)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "invalid authenticated user",
		})
		return
	}

	var v validator.Validator

	v.Check(input.Area != "", "area", "must be provided")
	v.Check(len(input.DishIDs) > 0, "dish_ids", "must contain at least one dish")

	items := make([]menu.Dish, 0, len(input.DishIDs))

	for _, id := range input.DishIDs {
		dish, err := app.dishes.ByID(id)

		if errors.Is(err, menu.ErrNotFound) {
			v.AddError("dish_ids", "unknown dish ID: "+id)
			continue
		}

		if err != nil {
			app.serverError(w, r, err)
			return
		}

		items = append(items, dish)
	}

	if !v.Valid() {
		app.failedValidation(w, r, v.Errors)
		return
	}

	o := order.New(input.Area, u.Phone, items)
	o.UserID = u.ID

	total, err := o.TotalSantim()
	if err != nil {
		v.AddError("area", "is not a supported delivery area")
		app.failedValidation(w, r, v.Errors)
		return
	}

	o.Total = total

	err = app.orders.Create(&o)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	notification := notify.Notification{
		To:       notify.Recipient{Phone: u.Phone},
		Template: "order.created",
		Data: map[string]any{
			"user_id":  u.ID,
			"order_id": o.ID,
			"area":     o.Area,
		},
	}

	app.sendNotification(notification)

	w.Header().Set("Location", "/orders/"+o.ID)

	writeJSON(w, http.StatusCreated, envelope{
		"data": o,
	})
}
