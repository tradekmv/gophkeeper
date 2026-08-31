// Package middleware provides tests for HTTP middleware.
package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRequestID(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rid := r.Context().Value(ctxKeyReqID)
		if rid == nil {
			t.Error("Request ID not set in context")
		}
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	RequestID(handler).ServeHTTP(w, req)

	if w.Header().Get("X-Request-ID") == "" {
		t.Error("X-Request-ID header not set")
	}
}

func TestRequestIDPreservesExisting(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rid := r.Context().Value(ctxKeyReqID)
		if rid != "existing-id" {
			t.Errorf("Request ID = %v, want existing-id", rid)
		}
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Request-ID", "existing-id")
	w := httptest.NewRecorder()

	RequestID(handler).ServeHTTP(w, req)

	if w.Header().Get("X-Request-ID") != "existing-id" {
		t.Errorf("X-Request-ID = %s, want existing-id", w.Header().Get("X-Request-ID"))
	}
}

func TestRecoverer(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	Recoverer(handler).ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Status = %d, want %d", w.Code, http.StatusInternalServerError)
	}
}

func TestCORS(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	r := CORS("https://example.com")(handler)

	// Test preflight
	req := httptest.NewRequest("OPTIONS", "/test", nil)
	req.Header.Set("Origin", "https://example.com")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("OPTIONS status = %d, want %d", w.Code, http.StatusNoContent)
	}

	// Test CORS headers
	if w.Header().Get("Access-Control-Allow-Origin") != "https://example.com" {
		t.Error("Access-Control-Allow-Origin header not set")
	}

	// Test non-allowed origin
	req2 := httptest.NewRequest("GET", "/test", nil)
	req2.Header.Set("Origin", "https://other.com")
	w2 := httptest.NewRecorder()

	r.ServeHTTP(w2, req2)

	if w2.Header().Get("Access-Control-Allow-Origin") == "https://other.com" {
		t.Error("Should not allow other origins")
	}
}

func TestRateLimiter(t *testing.T) {
	// Test that RateLimiter is created correctly
	rl := NewRateLimiter(1, 5)
	if rl == nil {
		t.Error("NewRateLimiter returned nil")
	}
	if rl.max != 5 {
		t.Errorf("max = %d, want 5", rl.max)
	}
	if rl.rate != 1 {
		t.Errorf("rate = %d, want 1", rl.rate)
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	// Just test that middleware is created without panicking
	rl := NewRateLimiter(1, 10)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	middleware := RateLimit(rl)(handler)
	if middleware == nil {
		t.Error("RateLimit() returned nil")
	}

	// Verify it wraps correctly
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	middleware.ServeHTTP(w, req)

	// Status should be OK since bucket is initialized with max
	if w.Code != http.StatusOK {
		t.Errorf("Status = %d, want %d", w.Code, http.StatusOK)
	}
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		name   string
		header string
		addr   string
		want   string
	}{
		{"XFF single", "1.2.3.4", "127.0.0.1:1234", "1.2.3.4"},
		{"XFF multiple", "1.2.3.4, 5.6.7.8", "127.0.0.1:1234", "1.2.3.4"},
		{"XRI", "", "5.6.7.8:1234", "5.6.7.8"},
		{"RemoteAddr", "", "192.168.1.1:1234", "192.168.1.1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test", nil)
			if tt.header != "" {
				req.Header.Set("X-Forwarded-For", tt.header)
			}
			req.RemoteAddr = tt.addr

			got := clientIP(req)
			if got != tt.want {
				t.Errorf("clientIP() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestGenerateID(t *testing.T) {
	id1 := generateID()
	id2 := generateID()

	if id1 == "" || id2 == "" {
		t.Error("generateID() should return non-empty string")
	}

	if id1 == id2 {
		t.Error("generateID() should generate unique IDs")
	}
}

func TestGetUserID(t *testing.T) {
	ctx := context.WithValue(context.Background(), ContextKeyUserID, "user-123")

	if got := GetUserID(ctx); got != "user-123" {
		t.Errorf("GetUserID() = %s, want user-123", got)
	}

	emptyCtx := context.Background()
	if got := GetUserID(emptyCtx); got != "" {
		t.Errorf("GetUserID() from empty ctx = %s, want empty", got)
	}
}

func TestMin(t *testing.T) {
	if min(1, 2) != 1 {
		t.Error("min(1, 2) should be 1")
	}
	if min(2, 1) != 1 {
		t.Error("min(2, 1) should be 1")
	}
	if min(1, 1) != 1 {
		t.Error("min(1, 1) should be 1")
	}
}

func TestCORSAllowAll(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	r := CORS("*")(handler)

	// Test with any origin
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "https://any.com")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Error("Should allow any origin with *")
	}
}

func TestCORSNoOrigin(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	r := CORS("https://example.com")(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	// No Origin header
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Status = %d", w.Code)
	}
}

func TestCORSPreflightWithWildcard(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	r := CORS("*")(handler)

	req := httptest.NewRequest("OPTIONS", "/test", nil)
	req.Header.Set("Origin", "https://any.com")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("OPTIONS status = %d", w.Code)
	}
}

func TestRateLimiterAllow(t *testing.T) {
	rl := NewRateLimiter(10, 100)

	// First request should be allowed
	if !rl.Allow("ip1") {
		t.Error("First request should be allowed")
	}
}

func TestRateLimiterDeny(t *testing.T) {
	rl := NewRateLimiter(1, 1) // 1 request per second, max 1

	// Exhaust all tokens
	for i := 0; i < 100; i++ {
		rl.Allow("ip-test")
	}

	// Next should be denied
	if rl.Allow("ip-test") {
		t.Error("Should be denied after exhausting tokens")
	}
}

func TestRateLimiterMultipleIPs(t *testing.T) {
	rl := NewRateLimiter(1, 5)

	// Use up tokens for IP1
	for i := 0; i < 5; i++ {
		rl.Allow("ip1")
	}

	// IP1 should be denied
	if rl.Allow("ip1") {
		t.Error("IP1 should be denied")
	}

	// IP2 should still be allowed
	if !rl.Allow("ip2") {
		t.Error("IP2 should be allowed")
	}
}

func TestRateLimiterNew(t *testing.T) {
	rl := NewRateLimiter(5, 20)
	if rl == nil {
		t.Fatal("NewRateLimiter returned nil")
	}
	if rl.rate != 5 {
		t.Errorf("rate = %d", rl.rate)
	}
	if rl.max != 20 {
		t.Errorf("max = %d", rl.max)
	}
	if rl.ttl != 5*time.Minute {
		t.Errorf("ttl = %v", rl.ttl)
	}
}

func TestStatusWriter(t *testing.T) {
	sw := &statusWriter{ResponseWriter: httptest.NewRecorder(), status: 0}
	sw.WriteHeader(200)
	if sw.status != 200 {
		t.Errorf("status = %d", sw.status)
	}

	// Second WriteHeader should be ignored
	sw.WriteHeader(500)
	if sw.status != 200 {
		t.Errorf("status changed to %d", sw.status)
	}
}

func TestRecovererNoPanic(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	Recoverer(handler).ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Status = %d", w.Code)
	}
}

func TestGetUserIDEmpty(t *testing.T) {
	if got := GetUserID(context.Background()); got != "" {
		t.Errorf("GetUserID() = %s", got)
	}
}

func TestGenerateIDUniqueness(t *testing.T) {
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id := generateID()
		if ids[id] {
			t.Error("generateID() produced duplicate")
		}
		ids[id] = true
	}
}
