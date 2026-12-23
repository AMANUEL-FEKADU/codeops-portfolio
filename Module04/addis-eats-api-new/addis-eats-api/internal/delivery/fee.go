package delivery

import "errors"

// FreeDeliveryThresholdSantim is 500.00 ETB expressed in santim (Day 52).
const FreeDeliveryThresholdSantim = 50_000

// ServedAreas is the single allow-list of Addis Ababa delivery areas.
var ServedAreas = []string{
	"Bole",
	"Kazanchis",
	"Piassa",
	"Megenagna",
}

// ErrUnservedArea is returned when an area is outside ServedAreas.
var ErrUnservedArea = errors.New("unserved delivery area")

// FeeSantim returns the delivery fee in santim for a given area and subtotal.
// Orders at or above 500.00 ETB (50,000 santim) qualify for free delivery.
func FeeSantim(area string, subtotalSantim int) (int, error) {
	var fee int
	switch area {
	case "Bole":
		fee = 3_000
	case "Kazanchis":
		fee = 3_500
	case "Piassa":
		fee = 4_000
	case "Megenagna":
		fee = 4_500
	default:
		return 0, ErrUnservedArea
	}

	if subtotalSantim >= FreeDeliveryThresholdSantim {
		return 0, nil
	}
	return fee, nil
}
