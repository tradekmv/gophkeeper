// Package middleware provides HTTP middleware.
package middleware

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const ctxKeyReqID = "reqid"

// RequestID middleware adds or generates X-Request-ID header for request tracing.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rid := r.Header.Get("X-Request-ID")
		if rid == "" {
			rid = generateID()
		}
		ctx := context.WithValue(r.Context(), ctxKeyReqID, rid)
		w.Header().Set("X-Request-ID", rid)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	return w.ResponseWriter.Write(b)
}

// Recoverer middleware recovers from panics and returns 500 Internal Server Error.
func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if e := recover(); e != nil {
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(map[string]string{"error": "internal error"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// CORS returns middleware that handles Cross-Origin Resource Sharing.
// When origins includes "*", credentials are not sent (per spec).
// Otherwise, specific origins are allowed with credentials enabled.
func CORS(origins ...string) func(http.Handler) http.Handler {
	m := make(map[string]bool)
	for _, o := range origins {
		m[o] = true
	}
	// Allow all if no origins specified
	allowAll := len(origins) == 0 || (len(origins) == 1 && origins[0] == "*")
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin == "" {
				next.ServeHTTP(w, r)
				return
			}
			// Allow if all origins allowed or specific origin matches
			if allowAll || m[origin] {
				// When using wildcard, cannot use with credentials
				if allowAll {
					w.Header().Set("Access-Control-Allow-Origin", "*")
				} else {
					w.Header().Set("Access-Control-Allow-Origin", origin)
					w.Header().Set("Access-Control-Allow-Credentials", "true")
				}
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RateLimiter implements token bucket rate limiting per IP address.
type RateLimiter struct {
	mu   sync.Mutex
	b    map[string]*tokBucket
	rate int
	max  int
	ttl  time.Duration
}

// tokBucket holds token bucket state for a single client.
type tokBucket struct {
	tokens     int
	lastRefill time.Time
}

// NewRateLimiter creates a new rate limiter with given rate (tokens/second) and max (bucket size).
func NewRateLimiter(rate, max int) *RateLimiter {
	return &RateLimiter{b: make(map[string]*tokBucket), rate: rate, max: max, ttl: 5 * time.Minute}
}

// Allow checks if request from IP is allowed under rate limit.
func (rl *RateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	b, ok := rl.b[ip]
	if !ok {
		// Create bucket with max-1 tokens (first token is consumed on creation)
		rl.b[ip] = &tokBucket{tokens: rl.max - 1, lastRefill: now}
		return true
	}

	// Prune old entries periodically
	if len(rl.b) > 1000 {
		for k, v := range rl.b {
			if now.Sub(v.lastRefill) > rl.ttl {
				delete(rl.b, k)
			}
		}
	}

	// Refill tokens
	if t := int(now.Sub(b.lastRefill).Seconds()) * rl.rate; t > 0 {
		b.tokens = min(b.tokens+t, rl.max)
		b.lastRefill = now
	}

	if b.tokens > 0 {
		b.tokens--
		return true
	}
	return false
}

// RateLimit returns middleware that rate limits requests using the given RateLimiter.
func RateLimit(rl *RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !rl.Allow(clientIP(r)) {
				w.WriteHeader(http.StatusTooManyRequests)
				w.Header().Set("Retry-After", "60")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if i := strings.IndexByte(xff, ','); i >= 0 {
			return strings.TrimSpace(xff[:i])
		}
		return xff
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}

var idCounter uint64

func generateID() string {
	n := atomic.AddUint64(&idCounter, 1)
	return strconv.FormatUint(uint64(time.Now().UnixNano())+n, 36)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
