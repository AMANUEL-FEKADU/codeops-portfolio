package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const infoKey contextKey = "requestInfo"

// requestInfo is shared by pointer, so requireAuth can add the user ID later.
type requestInfo struct{ id, userID string }

// A client's request ID ends up in our logs, so only safe characters are accepted.
var requestIDRx = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)

func (app *application) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if !requestIDRx.MatchString(id) {
			b := make([]byte, 12)
			_, _ = rand.Read(b)
			id = hex.EncodeToString(b)
		}
		w.Header().Set("X-Request-Id", id)
		ctx := context.WithValue(r.Context(), infoKey, &requestInfo{id: id})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// Hijack lets the WebSocket upgrade pass through this wrapper.
func (w *statusWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return http.NewResponseController(w.ResponseWriter).Hijack()
}

// logRequest writes one JSON line per request. The query string is left out: it can hold a ticket.
func (app *application) logRequest(next http.Handler) http.Handler {
	logger := slog.New(slog.NewJSONHandler(app.logger.Writer(), nil))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		i, ok := r.Context().Value(infoKey).(*requestInfo)
		if !ok {
			return
		}
		logger.Info("request", "request_id", i.id, "method", r.Method, "path", r.URL.Path,
			"status", sw.status, "duration_ms", time.Since(start).Milliseconds(), "user_id", i.userID)
	})
}

// clientKey identifies the caller for the general rate limit.
func (app *application) clientKey(r *http.Request) string {
	if raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		if c, err := app.auth.Verify(raw); err == nil {
			return "u:" + c.Sub
		}
	}
	return clientIP(r)
}

// rateLimit skips Swagger, whose page loads several files at once.
func (app *application) rateLimit(next http.Handler) http.Handler {
	limited := app.global.middleware(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/swagger/") {
			next.ServeHTTP(w, r)
			return
		}
		limited.ServeHTTP(w, r)
	})
}
