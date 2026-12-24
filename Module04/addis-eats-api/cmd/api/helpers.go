package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"unicode"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/validator"
)

const maxJSONBytes int64 = 1_048_576 // 1 MB (Day 55 & 63)

type envelope map[string]any

// writeJSON writes status and JSON body with Content-Type: application/json.
func writeJSON(w http.ResponseWriter, status int, data envelope) {
	b, err := json.Marshal(data)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"message":"internal server error"}}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(b)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, envelope{
		"error": map[string]any{
			"message":    message,
			"request_id": w.Header().Get("X-Request-Id"),
		},
	})
}

// decodeJSON caps request body size, rejects unknown fields, and forbids trailing JSON.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBytes)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return fmt.Errorf("body must not be larger than %d bytes", maxJSONBytes)
		}
		return errors.New("malformed JSON body")
	}

	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("body must contain a single JSON object")
	}
	return nil
}

// readID checks the {id} path parameter for sane length and characters (Day 56).
func readID(r *http.Request) (string, error) {
	id := r.PathValue("id")
	if id == "" || len(id) > 32 {
		return "", errors.New("invalid id")
	}
	for _, c := range id {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) && c != '-' {
			return "", errors.New("invalid id")
		}
	}
	return id, nil
}

func readString(qs url.Values, key, def string) string {
	if v := qs.Get(key); v != "" {
		return v
	}
	return def
}

// readOptionalBool returns nil when absent so ?fasting=false differs from omitted (Day 72).
func readOptionalBool(qs url.Values, key string, v *validator.Validator) *bool {
	raw := qs.Get(key)
	if raw == "" {
		return nil
	}
	b, err := strconv.ParseBool(raw)
	if err != nil {
		v.AddError(key, "must be true or false")
		return nil
	}
	return &b
}

func readInt(qs url.Values, key string, def int, v *validator.Validator) int {
	raw := qs.Get(key)
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		v.AddError(key, "must be a positive integer")
		return def
	}
	return n
}

func clamp(n, minVal, maxVal int) int {
	if n < minVal {
		return minVal
	}
	if n > maxVal {
		return maxVal
	}
	return n
}

func readSort(qs url.Values, allowed []string, def string, v *validator.Validator) string {
	s := readString(qs, "sort", def)
	if !slices.Contains(allowed, s) {
		v.AddError("sort", "must be one of the supported sort fields")
		return def
	}
	return s
}

// pageMeta computes pagination metadata in one helper for all list handlers (Day 72).
func pageMeta(page, limit, total int) map[string]int {
	totalPages := 0
	if total > 0 {
		totalPages = (total + limit - 1) / limit
	}
	return map[string]int{
		"page":        page,
		"limit":       limit,
		"total":       total,
		"total_pages": totalPages,
	}
}
