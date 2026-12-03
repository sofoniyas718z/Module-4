package order

import (
	"errors"
	"fmt"

	"github.com/sofoniyas718z/Module-4/internal/delivery"
	"github.com/sofoniyas718z/Module-4/internal/menu"
)

var ErrEmptyOrder = errors.New("order is empty")

const ServiceFeePercent = 5

type Order struct {
	Items []menu.Dish
	Area  string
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

	total := subtotal + serviceFee + deliveryFee

	return total, nil
}
