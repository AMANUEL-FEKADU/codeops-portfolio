package order

import (
	"encoding/json"
	"fmt"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/user"
)

// Status represents a step in the order lifecycle (Day 71 & 72).
type Status string

const (
	Pending   Status = "pending"
	Accepted  Status = "accepted"
	Preparing Status = "preparing"
	OnTheWay  Status = "on_the_way"
	Delivered Status = "delivered"
	Cancelled Status = "cancelled"
)

// AllStatuses lists the lifecycle states used in table tests.
var AllStatuses = []Status{
	Pending,
	Accepted,
	Preparing,
	OnTheWay,
	Delivered,
	Cancelled,
}

// String implements fmt.Stringer.
func (s Status) String() string {
	return string(s)
}

// ValidStatus reports whether raw matches a known order Status.
func ValidStatus(s Status) bool {
	for _, candidate := range AllStatuses {
		if s == candidate {
			return true
		}
	}
	return false
}

// MarshalJSON encodes a Status as its string value.
func (s Status) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(s))
}

// UnmarshalJSON decodes a string into a Status.
func (s *Status) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("status must be a string")
	}
	*s = Status(raw)
	return nil
}

type transition struct {
	from Status
	to   Status
	role user.Role
}

// allowed is deny-by-default: any missing transition returns false (Day 72).
var allowed = map[transition]bool{
	{Pending, Cancelled, user.RoleCustomer}:  true,
	{Pending, Accepted, user.RoleRestaurant}: true,
	// A restaurant rejects an order by cancelling it while it is still pending.
	{Pending, Cancelled, user.RoleRestaurant}:  true,
	{Accepted, Preparing, user.RoleRestaurant}: true,
	{Preparing, OnTheWay, user.RoleCourier}:    true,
	{OnTheWay, Delivered, user.RoleCourier}:    true,
}

// CanTransition reports whether role may move an order from -> to.
func CanTransition(from, to Status, role user.Role) bool {
	return allowed[transition{from: from, to: to, role: role}]
}
