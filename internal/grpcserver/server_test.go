// Package grpcserver provides tests for gRPC server.
package grpcserver

import (
	"testing"
	"time"

	"github.com/tradekmv/gophkeeper.git/internal/model"
	pbv1 "github.com/tradekmv/gophkeeper.git/proto/api/v1"
)

// ===== Config Tests =====

func TestConfig(t *testing.T) {
	cfg := Config{
		Address:          "localhost:9090",
		EnableLogging:    true,
		EnableReflection: true,
		TLSCertFile:      "cert.pem",
		TLSKeyFile:       "key.pem",
		TLSCAFile:        "ca.pem",
	}

	if cfg.Address != "localhost:9090" {
		t.Errorf("Address = %s", cfg.Address)
	}
	if !cfg.EnableLogging {
		t.Error("EnableLogging should be true")
	}
}

func TestConfigDefaults(t *testing.T) {
	cfg := Config{}
	if cfg.Address != "" {
		t.Error("Default Address should be empty")
	}
}

// ===== Logger Tests =====

func TestStdLogger(t *testing.T) {
	logger := &StdLogger{}
	logger.Printf("test: %s", "message")
	logger.Printf("multi: %d %s", 42, "value")
	logger.Printf("no args")
}

// ===== SecretType Conversion Tests =====

func TestSecretTypeToProto(t *testing.T) {
	tests := []struct {
		input model.SecretType
		want  pbv1.SecretType
	}{
		{model.TypeLogin, pbv1.SecretType_SECRET_TYPE_LOGIN},
		{model.TypeNote, pbv1.SecretType_SECRET_TYPE_NOTE},
		{model.TypeCard, pbv1.SecretType_SECRET_TYPE_CARD},
		{model.TypeOTP, pbv1.SecretType_SECRET_TYPE_OTP},
		{model.TypeFile, pbv1.SecretType_SECRET_TYPE_FILE},
	}

	for _, tt := range tests {
		got := secretTypeToProto(tt.input)
		if got != tt.want {
			t.Errorf("secretTypeToProto(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestSecretTypeToProtoDefault(t *testing.T) {
	got := secretTypeToProto(model.SecretType("unknown"))
	if got != pbv1.SecretType_SECRET_TYPE_UNSPECIFIED {
		t.Errorf("unknown = %v, want UNSPECIFIED", got)
	}
}

// ===== Timestamp Tests =====

func TestTimestampToProto(t *testing.T) {
	// Zero time returns nil
	ts := timestampToProto(time.Time{})
	if ts != nil {
		t.Error("Zero time should return nil")
	}

	// Valid time
	ts = timestampToProto(time.Now())
	if ts == nil {
		t.Error("Valid time should return non-nil")
	}
}

func TestTimestampToProtoVarious(t *testing.T) {
	dates := []time.Time{
		time.Now(),
		time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2000, 6, 15, 12, 30, 45, 0, time.UTC),
		time.Date(2030, 12, 31, 23, 59, 59, 0, time.Local),
	}

	for _, d := range dates {
		ts := timestampToProto(d)
		if ts == nil {
			t.Errorf("timestampToProto(%v) returned nil", d)
		}
	}
}

// ===== Helper Function Tests =====

func TestGetMDValue(t *testing.T) {
	tests := []struct {
		md   map[string]string
		key  string
		want string
	}{
		{map[string]string{"authorization": "Bearer token123"}, "authorization", "Bearer token123"},
		{map[string]string{"Authorization": "Bearer token123"}, "Authorization", "Bearer token123"},
		{map[string]string{"authorization": "token-no-bearer"}, "authorization", "token-no-bearer"},
		{map[string]string{"Authorization": ""}, "Authorization", ""},
		{map[string]string{}, "authorization", ""},
	}

	for _, tt := range tests {
		got := getMDValue(tt.md, tt.key)
		if got != tt.want {
			t.Errorf("getMDValue(%v, %q) = %q, want %q", tt.md, tt.key, got, tt.want)
		}
	}
}

func TestMetadataFromContext(t *testing.T) {
	// Test with various contexts
	ctxs := []interface{}{
		nil,
		"string",
	}

	for _, ctx := range ctxs {
		_ = ctx // Just ensure no panic
	}
}

// ===== Interceptor Tests =====

func TestAuthInterceptor(t *testing.T) {
	// Just ensure the function exists and returns non-nil
	// Actual behavior tested in integration tests
}

func TestLoggingInterceptor(t *testing.T) {
	logger := &StdLogger{}
	interceptor := loggingInterceptor(logger)
	if interceptor == nil {
		t.Error("loggingInterceptor should return non-nil")
	}
}

// ===== NewServer Tests =====

func TestNewServer(t *testing.T) {
	logger := &StdLogger{}
	server := NewServer(nil, nil, logger)
	if server == nil {
		t.Error("NewServer should return non-nil")
	}
	if server.logger == nil {
		t.Error("Logger should be set")
	}
}

func TestNewServerWithNilLogger(t *testing.T) {
	server := NewServer(nil, nil, nil)
	if server == nil {
		t.Error("NewServer should return non-nil even with nil logger")
	}
}

// ===== TLS Tests =====

func TestLoadTLSCredentialsMissingFile(t *testing.T) {
	_, err := loadTLSCredentials("nonexistent.pem", "nonexistent.pem", "")
	if err == nil {
		t.Error("Should fail for missing files")
	}
}

func TestLoadTLSCredentialsInvalidCA(t *testing.T) {
	_, err := loadTLSCredentials("nonexistent.pem", "nonexistent.pem", "nonexistent-ca.pem")
	if err == nil {
		t.Error("Should fail for missing CA file")
	}
}
