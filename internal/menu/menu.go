package menu

import (
	"errors"
	"sort"
)

var ErrNotFound = errors.New("dish not found")

type Dish struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	PriceSantim  int    `json:"price_santim"`
	IsFasting    bool   `json:"is_fasting"`
	RestaurantID string `json:"-"`
	ImageKey     string `json:"-"`
	ImageType    string `json:"-"`
	ImageURL     string `json:"image_url,omitempty"`
}

type Query struct {
	Fasting *bool
	Sort    string
}

type DishReader interface {
	Page(query Query, page, limit int) ([]Dish, int, error)
	ByID(id string) (Dish, error)
}

type DishImageWriter interface {
	UpdateImage(id, key, contentType string) (Dish, error)
}

func Menu() []Dish {
	return []Dish{
		{ID: "d1", Name: "Doro Wat", PriceSantim: 45000, IsFasting: false, RestaurantID: "user-3"},
		{ID: "d2", Name: "Shiro", PriceSantim: 18000, IsFasting: true, RestaurantID: "user-3"},
		{ID: "d3", Name: "Tibs", PriceSantim: 38000, IsFasting: false, RestaurantID: "user-3"},
		{ID: "d4", Name: "Misir Wat", PriceSantim: 16000, IsFasting: true, RestaurantID: "user-3"},
		{ID: "d5", Name: "Kitfo", PriceSantim: 42000, IsFasting: false, RestaurantID: "user-3"},
		{ID: "d6", Name: "Beyaynet", PriceSantim: 25000, IsFasting: true, RestaurantID: "user-3"},
		{ID: "d7", Name: "Firfir", PriceSantim: 20000, IsFasting: true, RestaurantID: "user-3"},
		{ID: "d8", Name: "Chechebsa", PriceSantim: 15000, IsFasting: true, RestaurantID: "user-3"},
	}
}

func Filter(dishes []Dish, query Query) []Dish {
	filtered := make([]Dish, 0, len(dishes))

	for _, dish := range dishes {
		if query.Fasting != nil && dish.IsFasting != *query.Fasting {
			continue
		}

		filtered = append(filtered, dish)
	}

	switch query.Sort {
	case "price":
		sort.Slice(filtered, func(i, j int) bool {
			return filtered[i].PriceSantim < filtered[j].PriceSantim
		})
	case "name":
		sort.Slice(filtered, func(i, j int) bool {
			return filtered[i].Name < filtered[j].Name
		})
	}

	return filtered
}
