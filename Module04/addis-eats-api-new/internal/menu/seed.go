package menu

import "context"

// Seed loads twelve Addis Eats dishes from Kategna (u-kategna) and Yod Abyssinia (u-yod).
// Development use only (Day 72).
func Seed(ctx context.Context, s Store) error {
	dishes := []Dish{
		{ID: "d-1", RestaurantID: "u-kategna", Name: "Shiro Tagabino", PriceSantim: 18500, IsFasting: true, IsAvailable: true},
		{ID: "d-2", RestaurantID: "u-kategna", Name: "Doro Wat (ዶሮ ወጥ)", PriceSantim: 38000, IsFasting: false, IsAvailable: true},
		{ID: "d-3", RestaurantID: "u-kategna", Name: "Misir Wat (ምስር ወጥ)", PriceSantim: 14500, IsFasting: true, IsAvailable: true},
		{ID: "d-4", RestaurantID: "u-kategna", Name: "Beyaynetu", PriceSantim: 22000, IsFasting: true, IsAvailable: true},
		{ID: "d-5", RestaurantID: "u-kategna", Name: "Kitfo (ክትፎ)", PriceSantim: 42000, IsFasting: false, IsAvailable: true},
		{ID: "d-6", RestaurantID: "u-kategna", Name: "Tibs Firfir", PriceSantim: 31000, IsFasting: false, IsAvailable: true},
		{ID: "d-7", RestaurantID: "u-yod", Name: "Derek Tibs", PriceSantim: 36000, IsFasting: false, IsAvailable: true},
		{ID: "d-8", RestaurantID: "u-yod", Name: "Gomen Besiga", PriceSantim: 29500, IsFasting: false, IsAvailable: true},
		{ID: "d-9", RestaurantID: "u-yod", Name: "Kik Alicha", PriceSantim: 13500, IsFasting: true, IsAvailable: true},
		{ID: "d-10", RestaurantID: "u-yod", Name: "Timatim Kurt", PriceSantim: 12000, IsFasting: true, IsAvailable: true},
		{ID: "d-11", RestaurantID: "u-yod", Name: "Key Wat", PriceSantim: 33500, IsFasting: false, IsAvailable: true},
		{ID: "d-12", RestaurantID: "u-yod", Name: "Atakilt Wat", PriceSantim: 15000, IsFasting: true, IsAvailable: false},
	}

	for _, d := range dishes {
		if err := s.Create(ctx, d); err != nil {
			return err
		}
	}
	return nil
}
