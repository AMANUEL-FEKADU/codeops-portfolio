package validator

import (
	"regexp"
	"slices"
	"strings"
)

// PhoneRx matches Ethiopian mobile numbers after normalisation:
// 09 or 07 followed by exactly 8 digits (Day 58).
var PhoneRx = regexp.MustCompile(`^0[79][0-9]{8}$`)

// NormalisePhone removes spaces and hyphens and converts a leading +251 to 0.
func NormalisePhone(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "-", "")
	if strings.HasPrefix(s, "+251") {
		s = "0" + strings.TrimPrefix(s, "+251")
	}
	return s
}

// Validator collects field-keyed validation failures in one pass (Day 58).
type Validator struct {
	Errors map[string]string
}

// New returns an initialised Validator.
func New() *Validator {
	return &Validator{Errors: make(map[string]string)}
}

// Valid reports whether no validation errors were recorded.
func (v *Validator) Valid() bool {
	return len(v.Errors) == 0
}

// AddError records the first error message for a given JSON field name.
func (v *Validator) AddError(field, message string) {
	if _, exists := v.Errors[field]; !exists {
		v.Errors[field] = message
	}
}

// Check adds an error when ok is false.
func (v *Validator) Check(ok bool, field, message string) {
	if !ok {
		v.AddError(field, message)
	}
}

// Matches reports whether value matches the compiled regular expression.
func Matches(value string, rx *regexp.Regexp) bool {
	return rx.MatchString(value)
}

// In reports whether value appears in list.
func In(value string, list ...string) bool {
	return slices.Contains(list, value)
}

// Unique reports whether all values in the slice are distinct.
func Unique(values []string) bool {
	seen := make(map[string]bool, len(values))
	for _, val := range values {
		if seen[val] {
			return false
		}
		seen[val] = true
	}
	return true
}
