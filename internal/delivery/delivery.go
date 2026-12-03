package delivery

import "errors"

var ErrUnservedArea = errors.New("delivery area is not served")

const FreeDeliveryThresholdSantim = 100000

var fees = map[string]int{
	"Bole":      5000,
	"Piassa":    4000,
	"Kazanchis": 3500,
	"CMC":       6000,
}

func FeeSantim(area string) (int, error) {
	fee, ok := fees[area]

	if !ok {
		return 0, ErrUnservedArea
	}

	return fee, nil
}
