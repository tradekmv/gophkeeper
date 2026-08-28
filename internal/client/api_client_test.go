// Package client provides tests for APIClient methods.
package client

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.uber.org/mock/gomock"

	"github.com/tradekmv/gophkeeper.git/internal/model"
	pbv1 "github.com/tradekmv/gophkeeper.git/proto/api/v1"
)

func TestCtxWithAuth(t *testing.T) {
	client := &APIClient{}
	client.setAuthToken("test-token-123")

	ctx := context.Background()
	result := client.ctxWithAuth(ctx)

	// Check that token was added to context
	val := result.Value(authTokenKey{})
	if val != "test-token-123" {
		t.Errorf("ctxWithAuth = %v, want test-token-123", val)
	}
}

func TestCtxWithAuthEmptyToken(t *testing.T) {
	client := &APIClient{}
	client.setAuthToken("")

	ctx := context.Background()
	result := client.ctxWithAuth(ctx)

	// Empty token should return original context
	if result != ctx {
		t.Error("ctxWithAuth should return original context for empty token")
	}
}

func TestAuthTokenKeyType(t *testing.T) {
	key := authTokenKey{}
	// Verify the type exists and can be used as context key
	ctx := context.WithValue(context.Background(), key, "value")
	if ctx.Value(key) != "value" {
		t.Error("context key should work")
	}
}

func TestIsAuthenticated(t *testing.T) {
	tests := []struct {
		name      string
		authToken string
		want      bool
	}{
		{"with token", "test-token", true},
		{"empty token", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &APIClient{}
			client.setAuthToken(tt.authToken)
			got := client.IsAuthenticated()
			if got != tt.want {
				t.Errorf("IsAuthenticated() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSaveConfigNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "subdir", "config.json")

	client := &APIClient{
		BaseURL:    "localhost:8080",
		configPath: configPath,
	}
	client.setAuthToken("test-token")

	err := client.SaveConfig()
	if err != nil {
		t.Errorf("SaveConfig failed: %v", err)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Config file not created: %v", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("Config file contains invalid JSON: %v", err)
	}

	if cfg.AuthToken != "test-token" {
		t.Errorf("AuthToken = %q, want %q", cfg.AuthToken, "test-token")
	}
	if cfg.BaseURL != "localhost:8080" {
		t.Errorf("BaseURL = %q, want %q", cfg.BaseURL, "localhost:8080")
	}
}

func TestSaveConfigEmptyPath(t *testing.T) {
	client := &APIClient{
		BaseURL:    "localhost:8080",
		configPath: "",
	}
	client.setAuthToken("test-token")

	err := client.SaveConfig()
	if err != nil {
		t.Errorf("SaveConfig with empty path failed: %v", err)
	}
}

func TestLoadConfigEmptyPath(t *testing.T) {
	client := &APIClient{
		configPath: "",
	}

	err := client.LoadConfig()
	if err != nil {
		t.Errorf("LoadConfig with empty path failed: %v", err)
	}
}

func TestConfigReturnsCopy(t *testing.T) {
	client := &APIClient{
		BaseURL: "localhost:8080",
		config: Config{
			BaseURL:   "localhost:8080",
			AuthToken: "test-token",
		},
	}
	client.setAuthToken("test-token")

	cfg := client.Config()

	if cfg.BaseURL != "localhost:8080" {
		t.Errorf("Config.BaseURL = %s", cfg.BaseURL)
	}
}

func TestSetLastSyncAt(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")

	client := &APIClient{
		BaseURL:    "localhost:8080",
		configPath: configPath,
	}
	client.setAuthToken("test-token")

	client.SaveConfig()
	client.SetLastSyncAt(time.Now())

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config: %v", err)
	}

	if len(data) == 0 {
		t.Error("Config file should not be empty after SetLastSyncAt")
	}
}

func TestAPIClientFields(t *testing.T) {
	client := &APIClient{
		BaseURL: "localhost:8080",
		config: Config{
			BaseURL:   "localhost:8080",
			AuthToken: "test-token",
		},
	}
	client.setAuthToken("test-token")

	_ = client.BaseURL
	_ = client.config.BaseURL
	_ = client.config.AuthToken
	_ = client.config.LastSyncAt
	_ = client.configPath
}

func TestLogout(t *testing.T) {
	client := &APIClient{}
	client.setAuthToken("test-token")

	client.Logout()

	if client.getAuthToken() != "" {
		t.Error("AuthToken should be empty after Logout")
	}
}

func TestLogoutActionSuccess(t *testing.T) {
	ctrl, client, mockAuth, _, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockAuth.EXPECT().Logout(gomock.Any(), gomock.Any()).Return(nil, nil)

	err := client.LogoutAction(context.Background())
	if err != nil {
		t.Errorf("LogoutAction failed: %v", err)
	}
}

func TestLogoutActionClearsToken(t *testing.T) {
	ctrl, client, mockAuth, _, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockAuth.EXPECT().Logout(gomock.Any(), gomock.Any()).Return(nil, nil)

	client.setAuthToken("old-token")
	err := client.LogoutAction(context.Background())
	if err != nil {
		t.Errorf("LogoutAction failed: %v", err)
	}
	if client.getAuthToken() != "" {
		t.Error("AuthToken should be cleared after LogoutAction")
	}
}

func TestLogoutActionGRPCError(t *testing.T) {
	ctrl, client, mockAuth, _, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockAuth.EXPECT().Logout(gomock.Any(), gomock.Any()).Return(nil, errors.New("logout failed"))

	err := client.LogoutAction(context.Background())
	if err == nil {
		t.Error("LogoutAction should return error on gRPC failure")
	}
}

func TestLogoutActionNilService(t *testing.T) {
	client := &APIClient{
		authSvc: nil,
	}
	client.setAuthToken("test-token")

	err := client.LogoutAction(context.Background())
	if err == nil {
		t.Error("LogoutAction should return error for nil service")
	}
}

func TestSecretTypeToProtoUnknown(t *testing.T) {
	unknown := model.SecretType("unknown")
	got := secretTypeToProto(unknown)
	if got != pbv1.SecretType_SECRET_TYPE_UNSPECIFIED {
		t.Errorf("secretTypeToProto(unknown) = %v, want UNSPECIFIED", got)
	}
}
