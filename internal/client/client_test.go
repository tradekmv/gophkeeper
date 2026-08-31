// Package client provides tests for client functions.
package client

import (
	"context"
	"testing"
	"time"

	"github.com/tradekmv/gophkeeper.git/internal/model"
)

func TestNewTUI(t *testing.T) {
	client, _ := NewWithConfig("localhost:8080", "")
	tui := NewTUI(client)
	if tui == nil {
		t.Error("NewTUI should return non-nil")
	}
}

func TestAuthContextCreation(t *testing.T) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "auth", true)
	if ctx.Value("auth") != true {
		t.Error("Auth context should be set")
	}
}

func TestSecretTypes(t *testing.T) {
	types := []model.SecretType{
		model.TypeLogin,
		model.TypeNote,
		model.TypeCard,
		model.TypeOTP,
		model.TypeFile,
	}

	for _, typ := range types {
		if typ == "" {
			t.Error("SecretType should not be empty")
		}
	}
}

func TestConfigStruct(t *testing.T) {
	cfg := Config{
		BaseURL:    "http://localhost:8080",
		AuthToken:  "token123",
		LastSyncAt: "2024-01-01T00:00:00Z",
	}

	if cfg.BaseURL != "http://localhost:8080" {
		t.Errorf("BaseURL = %s", cfg.BaseURL)
	}
	if cfg.AuthToken != "token123" {
		t.Errorf("AuthToken = %s", cfg.AuthToken)
	}
}

func TestClientNew(t *testing.T) {
	client, _ := NewWithConfig("localhost:8080", "")
	if client == nil {
		t.Error("NewWithConfig should return non-nil")
	}
	if client.BaseURL != "localhost:8080" {
		t.Errorf("BaseURL = %s", client.BaseURL)
	}
}

func TestClientNewWithConfig(t *testing.T) {
	client, _ := NewWithConfig("https://api.example.com", "")
	if client == nil {
		t.Error("NewWithConfig should return non-nil")
	}
}

func TestClientNewWithConfigTLS(t *testing.T) {
	client, _ := NewWithConfigTLS("https://api.example.com", "")
	if client == nil {
		t.Error("NewWithConfigTLS should return non-nil")
	}
	if !client.TLS {
		t.Error("TLS should be enabled")
	}
}

func TestClientConfig(t *testing.T) {
	client, _ := NewWithConfig("test-url", "")
	_ = client.Config()
}

func TestClientIsAuthenticated(t *testing.T) {
	client, _ := NewWithConfig("localhost:8080", "")
	_ = client.IsAuthenticated()
}

func TestClientSetLastSyncAt(t *testing.T) {
	client, _ := NewWithConfig("localhost:8080", "")
	now := time.Now()
	client.SetLastSyncAt(now)
}

func TestClientLogout(t *testing.T) {
	client, _ := NewWithConfig("localhost:8080", "")
	client.setAuthToken("test-token")

	client.Logout()
	if client.getAuthToken() != "" {
		t.Error("AuthToken should be cleared")
	}
}

func TestParseUUID(t *testing.T) {
	tests := []struct {
		input   string
		wantErr bool
	}{
		{"550e8400-e29b-41d4-a716-446655440000", false},
		{"00000000-0000-0000-0000-000000000000", false},
		{"not-a-uuid", true},
		{"", true},
	}

	for _, tt := range tests {
		_, err := parseUUID(tt.input)
		if tt.wantErr && err == nil {
			t.Errorf("parseUUID(%q) should error", tt.input)
		}
		if !tt.wantErr && err != nil {
			t.Errorf("parseUUID(%q) should not error", tt.input)
		}
	}
}

func TestSecretTypeToProto(t *testing.T) {
	tests := []model.SecretType{
		model.TypeLogin,
		model.TypeNote,
		model.TypeCard,
		model.TypeOTP,
		model.TypeFile,
	}

	for _, tt := range tests {
		result := secretTypeToProto(tt)
		if result == 0 {
			t.Errorf("secretTypeToProto(%v) returned 0", tt)
		}
	}
}

func TestProtoToSecretType(t *testing.T) {
	result := protoToSecretType(0)
	_ = result
}

func TestClientCtxWithAuth(t *testing.T) {
	client, _ := NewWithConfig("localhost:8080", "")
	client.setAuthToken("test-token")

	ctx := client.ctxWithAuth(context.Background())
	if ctx == nil {
		t.Error("ctxWithAuth should return non-nil context")
	}
}

func TestAuthInterceptorEmptyToken(t *testing.T) {
	client, _ := NewWithConfig("localhost:8080", "")
	// AuthToken is empty, interceptor should still work (just skip adding header)
	interceptor := client.authInterceptor()
	if interceptor == nil {
		t.Error("authInterceptor should not be nil")
	}
}

func TestAuthInterceptorWithToken(t *testing.T) {
	client, _ := NewWithConfig("localhost:8080", "")
	client.setAuthToken("test-token")
	interceptor := client.authInterceptor()
	if interceptor == nil {
		t.Error("authInterceptor should not be nil even with token")
	}
}
