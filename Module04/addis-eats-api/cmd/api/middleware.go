package main

import (
	"context"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/auth"
	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/user"
)

type contextKey string

const userContextKey contextKey = "claims"

func claimsFrom(r *http.Request) auth.Claims {
	c, _ := r.Context().Value(userContextKey).(auth.Claims)
	return c
}

// recoverPanic catches panics on request goroutines so one bad request cannot crash the API.
func (app *application) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				w.Header().Set("Connection", "close")
				app.logger.Printf("panic recovered: %v", rec)
				writeError(w, http.StatusInternalServerError, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// secureHeaders sets baseline response headers verified by the Day 63 security audit.
func (app *application) secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Add("Vary", "Origin")
		next.ServeHTTP(w, r)
	})
}

// enableCORS only echoes Origin when it is an exact match in ALLOWED_ORIGINS (Day 63).
func (app *application) enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && slices.Contains(app.cfg.AllowedOrigins, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// requireAuth verifies Bearer HS256 JWTs and attaches claims to the request context (Day 61).
func (app *application) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Authorization")

		raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || raw == "" {
			app.invalidToken(w)
			return
		}

		claims, err := app.auth.Verify(raw)
		if err != nil {
			app.invalidToken(w)
			return
		}

		if i, ok := r.Context().Value(infoKey).(*requestInfo); ok {
			i.userID = claims.Sub // for the request log line
		}
		ctx := context.WithValue(r.Context(), userContextKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// requireRole fails closed with 403 when claims are missing or role is not allowed (Day 62).
func (app *application) requireRole(roles ...user.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := claimsFrom(r)
			if claims.Sub == "" || !slices.Contains(roles, claims.Role) {
				app.forbidden(w)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// Per-client token bucket rate limiter with idle eviction sweep (Day 63).
type clientBucket struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type clientLimiter struct {
	mu      sync.Mutex
	clients map[string]*clientBucket
	perSec  rate.Limit
	burst   int
	keyFor  func(*http.Request) string // optional: how to identify the caller
}

func newClientLimiter(perSec rate.Limit, burst int) *clientLimiter {
	return &clientLimiter{
		clients: make(map[string]*clientBucket),
		perSec:  perSec,
		burst:   burst,
	}
}

func (l *clientLimiter) sweep() {
	for {
		time.Sleep(time.Minute)
		l.mu.Lock()
		for k, b := range l.clients {
			if time.Since(b.lastSeen) > 3*time.Minute {
				delete(l.clients, k)
			}
		}
		l.mu.Unlock()
	}
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (l *clientLimiter) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := clientIP(r)
		if c := claimsFrom(r); c.Sub != "" {
			key = "u:" + c.Sub
		}
		if l.keyFor != nil {
			key = l.keyFor(r)
		}

		l.mu.Lock()
		b, found := l.clients[key]
		if !found {
			b = &clientBucket{limiter: rate.NewLimiter(l.perSec, l.burst)}
			l.clients[key] = b
		}
		b.lastSeen = time.Now()
		allowed := b.limiter.Allow()
		l.mu.Unlock()

		if !allowed {
			w.Header().Set("Retry-After", "1")
			writeError(w, http.StatusTooManyRequests, "rate limit exceeded")
			return
		}
		next.ServeHTTP(w, r)
	})
}
