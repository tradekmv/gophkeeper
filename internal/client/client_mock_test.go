// Package client provides tests for API client using generated mocks.
package client

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/tradekmv/gophkeeper.git/internal/model"
	pbv1 "github.com/tradekmv/gophkeeper.git/proto/api/v1"
)

func setupMockClient(t *testing.T) (*gomock.Controller, *APIClient, *MockAuthServiceClient, *MockSecretsServiceClient, *MockSyncServiceClient) {
	ctrl := gomock.NewController(t)

	client := &APIClient{}
	client.setAuthToken("test-token")

	mockAuth := NewMockAuthServiceClient(ctrl)
	mockSecrets := NewMockSecretsServiceClient(ctrl)
	mockSync := NewMockSyncServiceClient(ctrl)

	client.authSvc = mockAuth
	client.secretsSvc = mockSecrets
	client.syncSvc = mockSync

	return ctrl, client, mockAuth, mockSecrets, mockSync
}

func TestRegisterSuccess(t *testing.T) {
	ctrl, client, mockAuth, _, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockAuth.EXPECT().Register(gomock.Any(), gomock.Any()).Return(&pbv1.RegisterResponse{
		Id:    uuid.New().String(),
		Login: "testuser",
		Token: "jwt-token",
	}, nil)

	resp, err := client.Register(context.Background(), "testuser", "password123")
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if resp == nil {
		t.Fatal("Response should not be nil")
	}
}

func TestRegisterGRPCError(t *testing.T) {
	ctrl, client, mockAuth, _, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockAuth.EXPECT().Register(gomock.Any(), gomock.Any()).Return(nil, errors.New("user exists"))

	_, err := client.Register(context.Background(), "existinguser", "password")
	if err == nil {
		t.Error("Should return error for existing user")
	}
}

func TestLoginSuccess(t *testing.T) {
	ctrl, client, mockAuth, _, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockAuth.EXPECT().Login(gomock.Any(), gomock.Any()).Return(&pbv1.LoginResponse{
		Id:    "550e8400-e29b-41d4-a716-446655440000",
		Login: "testuser",
		Token: "jwt-token-123",
	}, nil)

	resp, err := client.Login(context.Background(), "testuser", "password123")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if resp == nil {
		t.Fatal("Response should not be nil")
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	ctrl, client, mockAuth, _, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockAuth.EXPECT().Login(gomock.Any(), gomock.Any()).Return(nil, errors.New("invalid credentials"))

	_, err := client.Login(context.Background(), "wronguser", "wrongpass")
	if err == nil {
		t.Error("Should return error for invalid credentials")
	}
}

func TestLogoutSuccess(t *testing.T) {
	ctrl, client, mockAuth, _, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockAuth.EXPECT().Logout(gomock.Any(), gomock.Any()).Return(nil, nil)

	err := client.LogoutAction(context.Background())
	if err != nil {
		t.Errorf("Logout failed: %v", err)
	}
}

// TestLogoutClearsToken removed - Logout() doesn't call gRPC

func TestListSecretsSuccess(t *testing.T) {
	ctrl, client, _, mockSecrets, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockSecrets.EXPECT().ListSecrets(gomock.Any(), gomock.Any()).Return(&pbv1.ListSecretsResponse{
		Secrets: []*pbv1.Secret{
			{Id: uuid.New().String(), Type: pbv1.SecretType_SECRET_TYPE_LOGIN, Metadata: "login1"},
			{Id: uuid.New().String(), Type: pbv1.SecretType_SECRET_TYPE_NOTE, Metadata: "note1"},
		},
	}, nil)

	secrets, err := client.ListSecrets(context.Background())
	if err != nil {
		t.Fatalf("ListSecrets failed: %v", err)
	}
	if len(secrets) != 2 {
		t.Errorf("Secrets = %d, want 2", len(secrets))
	}
}

func TestListSecretsEmpty(t *testing.T) {
	ctrl, client, _, mockSecrets, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockSecrets.EXPECT().ListSecrets(gomock.Any(), gomock.Any()).Return(&pbv1.ListSecretsResponse{
		Secrets: []*pbv1.Secret{},
	}, nil)

	secrets, err := client.ListSecrets(context.Background())
	if err != nil {
		t.Fatalf("ListSecrets failed: %v", err)
	}
	if len(secrets) != 0 {
		t.Errorf("Secrets = %d, want 0", len(secrets))
	}
}

func TestListSecretsError(t *testing.T) {
	ctrl, client, _, mockSecrets, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockSecrets.EXPECT().ListSecrets(gomock.Any(), gomock.Any()).Return(nil, errors.New("not authenticated"))

	_, err := client.ListSecrets(context.Background())
	if err == nil {
		t.Error("Should return error")
	}
}

func TestGetSecretSuccess(t *testing.T) {
	ctrl, client, _, mockSecrets, _ := setupMockClient(t)
	defer ctrl.Finish()
	secretID := uuid.New()

	mockSecrets.EXPECT().GetSecret(gomock.Any(), gomock.Any()).Return(&pbv1.GetSecretResponse{
		Secret: &pbv1.Secret{
			Id:       secretID.String(),
			Type:     pbv1.SecretType_SECRET_TYPE_LOGIN,
			Metadata: "test-login",
			Data:     `{"login":"user","password":"pass"}`,
		},
	}, nil)

	secret, err := client.GetSecret(context.Background(), secretID)
	if err != nil {
		t.Fatalf("GetSecret failed: %v", err)
	}
	if secret.ID == [16]byte{} {
		t.Error("Secret should have ID")
	}
}

func TestGetSecretNotFound(t *testing.T) {
	ctrl, client, _, mockSecrets, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockSecrets.EXPECT().GetSecret(gomock.Any(), gomock.Any()).Return(nil, errors.New("not found"))

	_, err := client.GetSecret(context.Background(), uuid.New())
	if err == nil {
		t.Error("Should return error for not found")
	}
}

func TestCreateSecretSuccess(t *testing.T) {
	ctrl, client, _, mockSecrets, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockSecrets.EXPECT().CreateSecret(gomock.Any(), gomock.Any()).Return(&pbv1.CreateSecretResponse{
		Secret: &pbv1.Secret{
			Id:       uuid.New().String(),
			Type:     pbv1.SecretType_SECRET_TYPE_LOGIN,
			Metadata: "new-login",
		},
	}, nil)

	secret := model.SecretRequest{
		Type:     model.TypeLogin,
		Metadata: "new-login",
		Data:     `{"login":"user","password":"pass"}`,
	}

	created, err := client.CreateSecret(context.Background(), secret)
	if err != nil {
		t.Fatalf("CreateSecret failed: %v", err)
	}
	if created.ID == [16]byte{} {
		t.Error("Created secret should have ID")
	}
}

func TestCreateSecretAllTypes(t *testing.T) {
	ctrl, client, _, mockSecrets, _ := setupMockClient(t)
	defer ctrl.Finish()

	for _, typ := range []model.SecretType{model.TypeLogin, model.TypeNote, model.TypeCard, model.TypeOTP, model.TypeFile} {
		mockSecrets.EXPECT().CreateSecret(gomock.Any(), gomock.Any()).Return(&pbv1.CreateSecretResponse{
			Secret: &pbv1.Secret{
				Id:       uuid.New().String(),
				Type:     secretTypeToProto(typ),
				Metadata: "test",
			},
		}, nil)

		secret := model.SecretRequest{
			Type:     typ,
			Metadata: "test",
		}

		_, err := client.CreateSecret(context.Background(), secret)
		if err != nil {
			t.Errorf("CreateSecret(%v) failed: %v", typ, err)
		}
	}
}

func TestUpdateSecretSuccess(t *testing.T) {
	ctrl, client, _, mockSecrets, _ := setupMockClient(t)
	defer ctrl.Finish()
	secretID := uuid.New()

	mockSecrets.EXPECT().UpdateSecret(gomock.Any(), gomock.Any()).Return(&pbv1.UpdateSecretResponse{
		Secret: &pbv1.Secret{
			Id:       secretID.String(),
			Type:     pbv1.SecretType_SECRET_TYPE_LOGIN,
			Metadata: "updated",
		},
	}, nil)

	secret := model.SecretRequest{
		Type:     model.TypeLogin,
		Metadata: "updated",
	}

	updated, err := client.UpdateSecret(context.Background(), secretID, secret)
	if err != nil {
		t.Fatalf("UpdateSecret failed: %v", err)
	}
	if updated.ID == [16]byte{} {
		t.Error("Updated secret should have ID")
	}
}

func TestDeleteSecretSuccess(t *testing.T) {
	ctrl, client, _, mockSecrets, _ := setupMockClient(t)
	defer ctrl.Finish()
	secretID := uuid.New()

	mockSecrets.EXPECT().DeleteSecret(gomock.Any(), gomock.Any()).Return(nil, nil)

	err := client.DeleteSecret(context.Background(), secretID)
	if err != nil {
		t.Errorf("DeleteSecret failed: %v", err)
	}
}

func TestDeleteSecretNotFound(t *testing.T) {
	ctrl, client, _, mockSecrets, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockSecrets.EXPECT().DeleteSecret(gomock.Any(), gomock.Any()).Return(nil, errors.New("not found"))

	err := client.DeleteSecret(context.Background(), uuid.New())
	if err == nil {
		t.Error("Should return error for not found")
	}
}

// SyncGet/SyncPost not in APIClient - removed

func TestClientNetworkError(t *testing.T) {
	ctrl, client, _, mockSecrets, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockSecrets.EXPECT().ListSecrets(gomock.Any(), gomock.Any()).Return(nil, errors.New("network error"))

	_, err := client.ListSecrets(context.Background())
	if err == nil {
		t.Error("Should return error for network failure")
	}
}

func TestMockGeneratorsExist(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	auth := NewMockAuthServiceClient(ctrl)
	secrets := NewMockSecretsServiceClient(ctrl)
	sync := NewMockSyncServiceClient(ctrl)

	if auth == nil || secrets == nil || sync == nil {
		t.Error("Mock clients should be created")
	}
}

func TestSecretTypeConversions(t *testing.T) {
	types := []model.SecretType{
		model.TypeLogin,
		model.TypeNote,
		model.TypeCard,
		model.TypeOTP,
		model.TypeFile,
	}

	for _, typ := range types {
		proto := secretTypeToProto(typ)
		back := protoToSecretType(proto)
		if back != typ {
			t.Errorf("Round-trip failed for %v", typ)
		}
	}
}

func TestParseUUIDVarious(t *testing.T) {
	tests := []struct {
		input string
		valid bool
	}{
		{"550e8400-e29b-41d4-a716-446655440000", true},
		{"not-a-uuid", false},
		{"", false},
	}

	for _, tt := range tests {
		result, err := parseUUID(tt.input)
		if tt.valid && (err != nil || result == [16]byte{}) {
			t.Errorf("parseUUID(%q) should not error and not be zero", tt.input)
		}
		if !tt.valid && err == nil {
			t.Errorf("parseUUID(%q) should error", tt.input)
		}
	}
}

func TestSecretFromProto(t *testing.T) {
	proto := &pbv1.Secret{
		Id:       "550e8400-e29b-41d4-a716-446655440000",
		Type:     pbv1.SecretType_SECRET_TYPE_LOGIN,
		Metadata: "test-login",
		Data:     `{"login":"user","password":"pass"}`,
	}

	result := secretFromProto(proto)
	if result.ID == [16]byte{} {
		t.Error("secretFromProto should parse ID")
	}
}

func TestRegisterError(t *testing.T) {
	ctrl, client, mockAuth, _, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockAuth.EXPECT().Register(gomock.Any(), gomock.Any()).Return(nil, errors.New("network error"))

	_, err := client.Register(context.Background(), "testuser", "password123")
	if err == nil {
		t.Error("Register should return error on network failure")
	}
}

func TestLoginError(t *testing.T) {
	ctrl, client, mockAuth, _, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockAuth.EXPECT().Login(gomock.Any(), gomock.Any()).Return(nil, errors.New("invalid credentials"))

	_, err := client.Login(context.Background(), "testuser", "wrongpassword")
	if err == nil {
		t.Error("Login should return error on invalid credentials")
	}
}

func TestCreateSecretError(t *testing.T) {
	ctrl, client, _, mockSecrets, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockSecrets.EXPECT().CreateSecret(gomock.Any(), gomock.Any()).Return(nil, errors.New("network error"))

	_, err := client.CreateSecret(context.Background(), model.SecretRequest{Type: model.TypeLogin})
	if err == nil {
		t.Error("CreateSecret should return error on network failure")
	}
}

func TestUpdateSecretError(t *testing.T) {
	ctrl, client, _, mockSecrets, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockSecrets.EXPECT().UpdateSecret(gomock.Any(), gomock.Any()).Return(nil, errors.New("network error"))

	_, err := client.UpdateSecret(context.Background(), uuid.New(), model.SecretRequest{Type: model.TypeLogin})
	if err == nil {
		t.Error("UpdateSecret should return error on network failure")
	}
}

func TestGetSecretError(t *testing.T) {
	ctrl, client, _, mockSecrets, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockSecrets.EXPECT().GetSecret(gomock.Any(), gomock.Any()).Return(nil, errors.New("network error"))

	_, err := client.GetSecret(context.Background(), uuid.New())
	if err == nil {
		t.Error("GetSecret should return error on network failure")
	}
}

func TestDeleteSecretError(t *testing.T) {
	ctrl, client, _, mockSecrets, _ := setupMockClient(t)
	defer ctrl.Finish()

	mockSecrets.EXPECT().DeleteSecret(gomock.Any(), gomock.Any()).Return(nil, errors.New("network error"))

	err := client.DeleteSecret(context.Background(), uuid.New())
	if err == nil {
		t.Error("DeleteSecret should return error on network failure")
	}
}

func TestListSecretsNilService(t *testing.T) {
	client := &APIClient{}
	_, err := client.ListSecrets(context.Background())
	if err == nil {
		t.Error("ListSecrets should return error for nil service")
	}
}

func TestGetSecretNilService(t *testing.T) {
	client := &APIClient{}
	_, err := client.GetSecret(context.Background(), uuid.New())
	if err == nil {
		t.Error("GetSecret should return error for nil service")
	}
}

func TestRegisterNilService(t *testing.T) {
	client := &APIClient{}
	_, err := client.Register(context.Background(), "test", "password")
	if err == nil {
		t.Error("Register should return error for nil service")
	}
}

func TestLoginNilService(t *testing.T) {
	client := &APIClient{}
	_, err := client.Login(context.Background(), "test", "password")
	if err == nil {
		t.Error("Login should return error for nil service")
	}
}

func TestGetSyncNilServiceClient(t *testing.T) {
	client := &APIClient{}
	_, err := client.GetSync(context.Background(), time.Now())
	if err == nil {
		t.Error("GetSync should return error for nil service")
	}
}

func TestPostSyncNilServiceClient(t *testing.T) {
	client := &APIClient{}
	_, err := client.PostSync(context.Background(), model.SyncRequest{})
	if err == nil {
		t.Error("PostSync should return error for nil service")
	}
}

func TestCreateSecretNilService(t *testing.T) {
	client := &APIClient{}
	_, err := client.CreateSecret(context.Background(), model.SecretRequest{})
	if err == nil {
		t.Error("CreateSecret should return error for nil service")
	}
}

func TestUpdateSecretNilService(t *testing.T) {
	client := &APIClient{}
	_, err := client.UpdateSecret(context.Background(), uuid.New(), model.SecretRequest{})
	if err == nil {
		t.Error("UpdateSecret should return error for nil service")
	}
}
