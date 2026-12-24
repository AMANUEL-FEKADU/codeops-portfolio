package user

import "context"

// Seed loads the three capstone users (plus a second restaurant so cross-owner
// 404 refusals can be tested directly). Development use only (Day 61 & 72).
func Seed(ctx context.Context, s Store) error {
	entries := []struct {
		id       string
		name     string
		phone    string
		role     Role
		password string
	}{
		{id: "u-almaz", name: "Almaz", phone: "0911223344", role: RoleCustomer, password: "almaz-pass-123"},
		{id: "u-dawit", name: "Dawit", phone: "0922334455", role: RoleCourier, password: "dawit-pass-123"},
		{id: "u-kategna", name: "Kategna", phone: "0933445566", role: RoleRestaurant, password: "kategna-pass-123"},
		{id: "u-yod", name: "Yod Abyssinia", phone: "0944556677", role: RoleRestaurant, password: "yod-pass-123"},
	}

	for _, e := range entries {
		hash, err := HashPassword(e.password)
		if err != nil {
			return err
		}
		if err := s.Create(ctx, User{
			ID:           e.id,
			Name:         e.name,
			Phone:        Phone(e.phone),
			Email:        e.id + "@example.com",
			Role:         e.role,
			PasswordHash: hash,
		}); err != nil {
			return err
		}
	}
	return nil
}
