package order

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/sofoniyas718z/Module-4/internal/delivery"
	"github.com/sofoniyas718z/Module-4/internal/menu"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusConfirmed Status = "confirmed"
	StatusPreparing Status = "preparing"
	StatusCompleted Status = "completed"
	StatusCancelled Status = "cancelled"
)

func (s Status) CanTransitionTo(next Status) bool {
	switch s {
	case StatusPending:
		return next == StatusConfirmed || next == StatusCancelled
	case StatusConfirmed:
		return next == StatusPreparing || next == StatusCancelled
	case StatusPreparing:
		return next == StatusCompleted
	default:
		return false
	}
}

func (s Status) String() string {
	return string(s)
}

func (s Status) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

var (
	ErrEmptyOrder              = errors.New("order is empty")
	ErrInvalidStatusTransition = errors.New("invalid status transition")
)

const ServiceFeePercent = 5

type Order struct {
	ID        string      `json:"id"`
	UserID    string      `json:"user_id"`
	CourierID string      `json:"courier_id,omitempty"`
	Area      string      `json:"area"`
	Phone     string      `json:"phone"`
	Items     []menu.Dish `json:"items"`
	PlacedAt  string      `json:"placed_at"`
	Total     int         `json:"total_santim"`
	Status    Status      `json:"status"`
}

type Query struct {
	Status       Status
	Area         string
	UserID       string
	CourierID    string
	RestaurantID string
}

func Filter(orders []*Order, query Query) []*Order {
	filtered := make([]*Order, 0, len(orders))

	for _, o := range orders {
		if query.Status != "" && o.Status != query.Status {
			continue
		}

		if query.Area != "" && o.Area != query.Area {
			continue
		}

		if query.UserID != "" && o.UserID != query.UserID {
			continue
		}

		if query.CourierID != "" && o.CourierID != query.CourierID {
			continue
		}

		if query.RestaurantID != "" {
			ownsDish := false

			for _, item := range o.Items {
				if item.RestaurantID == query.RestaurantID {
					ownsDish = true
					break
				}
			}

			if !ownsDish {
				continue
			}
		}

		filtered = append(filtered, o)
	}

	return filtered
}

func New(area string, phone string, items []menu.Dish) Order {
	return Order{
		Area:   area,
		Phone:  phone,
		Items:  items,
		Status: StatusPending,
	}
}

func (o *Order) AddItem(d menu.Dish) {
	o.Items = append(o.Items, d)
}

func (o Order) SubtotalSantim() int {
	total := 0

	for _, item := range o.Items {
		total += item.PriceSantim
	}

	return total
}

func (o Order) TotalSantim() (int, error) {
	if len(o.Items) == 0 {
		return 0, ErrEmptyOrder
	}

	subtotal := o.SubtotalSantim()
	serviceFee := subtotal * ServiceFeePercent / 100

	deliveryFee, err := delivery.FeeSantim(o.Area)
	if err != nil {
		return 0, fmt.Errorf("delivery fee: %w", err)
	}

	if subtotal >= delivery.FreeDeliveryThresholdSantim {
		deliveryFee = 0
	}

	return subtotal + serviceFee + deliveryFee, nil
}
