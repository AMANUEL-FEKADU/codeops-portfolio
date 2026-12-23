package validator

import "fmt"

// Error carries field-level validation failures across package boundaries
// without importing net/http (Day 58).
type Error struct {
	Fields map[string]string
}

// Error implements the standard error interface.
func (e *Error) Error() string {
	return fmt.Sprintf("validation failed on %d field(s)", len(e.Fields))
}
