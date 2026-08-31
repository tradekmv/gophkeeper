// Package config provides tests for configuration loading.
package config

import (
	"os"
	"testing"
)

func TestConfigIsProduction(t *testing.T) {
	tests := []struct {
		runEnv string
		want   bool
	}{
		{"prod", true},
		{"production", false}, // only "prod" is true
		{"PROD", false},       // case sensitive
		{"development", false},
		{"dev", false},
		{"test", false},
		{"", false},
	}

	for _, tt := range tests {
		cfg := &Config{RunEnv: tt.runEnv}
		if got := cfg.IsProduction(); got != tt.want {
			t.Errorf("IsProduction(%q) = %v, want %v", tt.runEnv, got, tt.want)
		}
	}
}

func TestConfigValidate(t *testing.T) {
	// Valid config - only DatabaseURI and AuthSecretKey required
	cfg := &Config{
		DatabaseURI:   "postgres://localhost/test",
		AuthSecretKey: "test-auth-secret-key",
	}

	err := cfg.Validate()
	if err != nil {
		t.Errorf("Valid config should not error: %v", err)
	}
}

func TestConfigValidateMissingDatabaseURI(t *testing.T) {
	cfg := &Config{
		AuthSecretKey: "test-auth-secret-key",
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("Missing DatabaseURI should error")
	}
}

func TestConfigValidateMissingAuthSecret(t *testing.T) {
	cfg := &Config{
		DatabaseURI: "postgres://localhost/test",
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("Missing AuthSecretKey should error")
	}
}

func TestConfigError(t *testing.T) {
	err := &ConfigError{Field: "DatabaseURI", Msg: "required"}
	expected := "DatabaseURI: required"
	if err.Error() != expected {
		t.Errorf("Error() = %s, want %s", err.Error(), expected)
	}
}

func TestConfigErrorEmpty(t *testing.T) {
	err := &ConfigError{}
	if err.Error() != ": " {
		t.Error("Empty ConfigError should return ': '")
	}
}

func TestConfigWithMinimalFields(t *testing.T) {
	cfg := &Config{
		DatabaseURI:   "postgres://localhost/test",
		AuthSecretKey: "auth-key",
		ServerAddress: "localhost:8080",
		EncryptionKey: "0123456789abcdef0123456789abcdef",
		GRPCAddress:   "localhost:9090",
		RunEnv:        "dev",
	}

	err := cfg.Validate()
	if err != nil {
		t.Errorf("Config with all fields should validate: %v", err)
	}
}

func TestConfigWithTLS(t *testing.T) {
	cfg := &Config{
		DatabaseURI:   "postgres://localhost/test",
		AuthSecretKey: "test-auth-secret-key",
		TLSCert:       "/path/to/cert.pem",
		TLSKey:        "/path/to/key.pem",
		TLSCA:         "/path/to/ca.pem",
	}

	err := cfg.Validate()
	if err != nil {
		t.Errorf("Config with TLS should validate: %v", err)
	}
}

func TestConfigWithGRPCEnabled(t *testing.T) {
	cfg := &Config{
		DatabaseURI:   "postgres://localhost/test",
		AuthSecretKey: "test-auth-secret-key",
		EnableGRPC:    true,
		GRPCAddress:   "localhost:9090",
	}

	err := cfg.Validate()
	if err != nil {
		t.Errorf("Config with gRPC enabled should validate: %v", err)
	}
}

func TestConfigEmptyFields(t *testing.T) {
	cfg := &Config{}

	err := cfg.Validate()
	if err == nil {
		t.Error("Empty config should error")
	}
}

func TestEnvOrDefault(t *testing.T) {
	os.Setenv("TEST_VAR", "value")
	defer os.Unsetenv("TEST_VAR")

	if got := envOrDefault("TEST_VAR", "fallback"); got != "value" {
		t.Errorf("envOrDefault() = %q, want %q", got, "value")
	}

	if got := envOrDefault("NONEXISTENT", "fallback"); got != "fallback" {
		t.Errorf("envOrDefault() = %q, want %q", got, "fallback")
	}
}

func TestEnvOrInt(t *testing.T) {
	os.Setenv("TEST_INT", "42")
	defer os.Unsetenv("TEST_INT")

	if got := envOrInt("TEST_INT", 0); got != 42 {
		t.Errorf("envOrInt() = %d, want %d", got, 42)
	}

	if got := envOrInt("NONEXISTENT", 99); got != 99 {
		t.Errorf("envOrInt() = %d, want %d", got, 99)
	}

	os.Setenv("TEST_INT", "invalid")
	if got := envOrInt("TEST_INT", 50); got != 50 {
		t.Errorf("envOrInt() with invalid value = %d, want %d", got, 50)
	}
}

func TestEnvOrBool(t *testing.T) {
	os.Setenv("TEST_BOOL", "true")
	defer os.Unsetenv("TEST_BOOL")

	if got := envOrBool("TEST_BOOL", false); !got {
		t.Error("envOrBool() should return true")
	}

	if got := envOrBool("NONEXISTENT", true); got != true {
		t.Error("envOrBool() should return fallback")
	}
}
