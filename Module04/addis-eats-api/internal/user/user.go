package user

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// Role identifies the kind of user interacting with the API (Day 61).
type Role string

const (
	RoleCustomer   Role = "customer"
	RoleCourier    Role = "courier"
	RoleRestaurant Role = "restaurant"
)

// Phone keeps Ethiopian mobile numbers from leaking into logs by accident.
type Phone string

// String redacts all but the last four digits when formatted as text.
func (p Phone) String() string {
	if len(p) <= 4 {
		return "****"
	}
	return "******" + string(p[len(p)-4:])
}

// ErrNotFound is returned when no user matches the lookup.
var ErrNotFound = errors.New("user not found")

// User is the domain representation of an Addis Eats account.
// Phone and PasswordHash carry json:"-" so they are never encoded (Day 61).
type User struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Phone        Phone  `json:"-"`
	Email        string `json:"-"`
	Role         Role   `json:"role"`
	PasswordHash []byte `json:"-"`
}

// HashPassword hashes a plaintext password with bcrypt cost 10 (Day 61).
func HashPassword(plaintext string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(plaintext), bcrypt.DefaultCost)
}

// PasswordMatches checks a plaintext password against the stored bcrypt hash.
func (u User) PasswordMatches(plaintext string) bool {
	return bcrypt.CompareHashAndPassword(u.PasswordHash, []byte(plaintext)) == nil
}

// Store defines user persistence with context on every method (Day 71/72).
type Store interface {
	ByID(ctx context.Context, id string) (User, error)
	ByPhone(ctx context.Context, phone string) (User, error)
	Create(ctx context.Context, u User) error
}
