// Package grpcserver provides integration tests for gRPC server.
package grpcserver

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/tradekmv/gophkeeper.git/internal/auth"
	"github.com/tradekmv/gophkeeper.git/internal/repository"
	pbv1 "github.com/tradekmv/gophkeeper.git/proto/api/v1"
)

func createTestServer() (*Server, *repository.MockStorage) {
	logger := &StdLogger{}
	mockStorage := repository.NewMockStorage()
	authSvc := auth.New(auth.Config{
		SecretKey: []byte("test-secret-key-for-testing-32b"),
		Issuer:    "gophkeeper-test",
		RunEnv:    "test",
	})
	return NewServer(mockStorage, authSvc, logger), mockStorage
}

// ===== Auth Service Tests =====

func TestAuthRegister(t *testing.T) {
	server, _ := createTestServer()

	ctx := context.Background()
	resp, err := server.Register(ctx, &pbv1.RegisterRequest{
		Login:    "testuser",
		Password: "password123",
	})

	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if resp.Login != "testuser" {
		t.Errorf("Login = %s, want testuser", resp.Login)
	}
	if resp.Token == "" {
		t.Error("Token should not be empty")
	}
}

func TestAuthRegisterEmptyLogin(t *testing.T) {
	server, _ := createTestServer()

	ctx := context.Background()
	_, err := server.Register(ctx, &pbv1.RegisterRequest{
		Login:    "",
		Password: "password123",
	})
	if err == nil {
		t.Error("Empty login should fail")
	}
}

func TestAuthRegisterEmptyPassword(t *testing.T) {
	server, _ := createTestServer()

	ctx := context.Background()
	_, err := server.Register(ctx, &pbv1.RegisterRequest{
		Login:    "testuser",
		Password: "",
	})
	if err == nil {
		t.Error("Empty password should fail")
	}
}

func TestAuthLogin(t *testing.T) {
	server, _ := createTestServer()

	ctx := context.Background()

	_, err := server.Register(ctx, &pbv1.RegisterRequest{
		Login:    "loginuser",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	resp, err := server.Login(ctx, &pbv1.LoginRequest{
		Login:    "loginuser",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if resp.Token == "" {
		t.Error("Token should not be empty")
	}
}

func TestAuthLoginWrongPassword(t *testing.T) {
	server, _ := createTestServer()

	ctx := context.Background()

	server.Register(ctx, &pbv1.RegisterRequest{
		Login:    "testuser",
		Password: "correctpassword",
	})

	_, err := server.Login(ctx, &pbv1.LoginRequest{
		Login:    "testuser",
		Password: "wrongpassword",
	})
	if err == nil {
		t.Error("Login with wrong password should fail")
	}
}

func TestAuthLogout(t *testing.T) {
	server, _ := createTestServer()

	ctx := context.Background()
	_, err := server.Logout(ctx, &emptypb.Empty{})
	if err != nil {
		t.Errorf("Logout failed: %v", err)
	}
}

// ===== Secrets Service Tests =====

func getAuthContext(t *testing.T, server *Server, login, password string) context.Context {
	ctx := context.Background()
	regResp, _ := server.Register(ctx, &pbv1.RegisterRequest{
		Login:    login,
		Password: password,
	})
	claims, _ := server.authSvc.ValidateToken(regResp.Token)
	return auth.ContextWithClaims(ctx, claims)
}

func TestSecretsCreate(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "testuser1", "password123")

	resp, err := server.CreateSecret(ctx, &pbv1.CreateSecretRequest{
		Type:     pbv1.SecretType_SECRET_TYPE_LOGIN,
		Metadata: "test login",
		Data:     `{"login":"user@test.com","password":"secretpass"}`,
	})
	if err != nil {
		t.Fatalf("CreateSecret failed: %v", err)
	}
	if resp.Secret == nil {
		t.Fatal("Secret should not be nil")
	}
	if resp.Secret.Id == "" {
		t.Error("Secret ID should not be empty")
	}
}

func TestSecretsList(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "testuser2", "password123")

	for i := 0; i < 3; i++ {
		_, err := server.CreateSecret(ctx, &pbv1.CreateSecretRequest{
			Type:     pbv1.SecretType_SECRET_TYPE_NOTE,
			Metadata: "test note",
			Data:     `{"content":"test content"}`,
		})
		if err != nil {
			t.Fatalf("CreateSecret failed: %v", err)
		}
	}

	resp, err := server.ListSecrets(ctx, &pbv1.ListSecretsRequest{})
	if err != nil {
		t.Fatalf("ListSecrets failed: %v", err)
	}
	if len(resp.Secrets) != 3 {
		t.Errorf("ListSecrets = %d, want 3", len(resp.Secrets))
	}
}

func TestSecretsGet(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "testuser3", "password123")

	createResp, err := server.CreateSecret(ctx, &pbv1.CreateSecretRequest{
		Type:     pbv1.SecretType_SECRET_TYPE_CARD,
		Metadata: "test card",
		Data:     `{"number":"4111111111111111"}`,
	})
	if err != nil {
		t.Fatalf("CreateSecret failed: %v", err)
	}

	getResp, err := server.GetSecret(ctx, &pbv1.GetSecretRequest{
		Id: createResp.Secret.Id,
	})
	if err != nil {
		t.Fatalf("GetSecret failed: %v", err)
	}
	if getResp.Secret.Metadata != "test card" {
		t.Errorf("Metadata = %s, want test card", getResp.Secret.Metadata)
	}
}

func TestSecretsGetNotFound(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "testuser4", "password123")

	_, err := server.GetSecret(ctx, &pbv1.GetSecretRequest{
		Id: uuid.New().String(),
	})
	if err == nil {
		t.Error("GetSecret with nonexistent ID should fail")
	}
}

func TestSecretsUpdate(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "testuser5", "password123")

	createResp, err := server.CreateSecret(ctx, &pbv1.CreateSecretRequest{
		Type:     pbv1.SecretType_SECRET_TYPE_LOGIN,
		Metadata: "original",
		Data:     `{"login":"old"}`,
	})
	if err != nil {
		t.Fatalf("CreateSecret failed: %v", err)
	}

	updateResp, err := server.UpdateSecret(ctx, &pbv1.UpdateSecretRequest{
		Id:       createResp.Secret.Id,
		Type:     pbv1.SecretType_SECRET_TYPE_LOGIN,
		Metadata: "updated",
		Data:     `{"login":"new"}`,
	})
	if err != nil {
		t.Fatalf("UpdateSecret failed: %v", err)
	}
	if updateResp.Secret.Metadata != "updated" {
		t.Errorf("Metadata = %s, want updated", updateResp.Secret.Metadata)
	}
}

func TestSecretsDelete(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "testuser6", "password123")

	createResp, err := server.CreateSecret(ctx, &pbv1.CreateSecretRequest{
		Type:     pbv1.SecretType_SECRET_TYPE_NOTE,
		Metadata: "to delete",
		Data:     `{"content":"will be deleted"}`,
	})
	if err != nil {
		t.Fatalf("CreateSecret failed: %v", err)
	}

	_, err = server.DeleteSecret(ctx, &pbv1.DeleteSecretRequest{
		Id: createResp.Secret.Id,
	})
	if err != nil {
		t.Fatalf("DeleteSecret failed: %v", err)
	}
}

func TestSecretsListAllTypes(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "testuser7", "password123")

	types := []pbv1.SecretType{
		pbv1.SecretType_SECRET_TYPE_LOGIN,
		pbv1.SecretType_SECRET_TYPE_NOTE,
		pbv1.SecretType_SECRET_TYPE_CARD,
		pbv1.SecretType_SECRET_TYPE_OTP,
		pbv1.SecretType_SECRET_TYPE_FILE,
	}

	for _, typ := range types {
		_, err := server.CreateSecret(ctx, &pbv1.CreateSecretRequest{
			Type:     typ,
			Metadata: "test type",
			Data:     `{"data":"test"}`,
		})
		if err != nil {
			t.Fatalf("CreateSecret failed: %v", err)
		}
	}

	resp, err := server.ListSecrets(ctx, &pbv1.ListSecretsRequest{})
	if err != nil {
		t.Fatalf("ListSecrets failed: %v", err)
	}
	if len(resp.Secrets) != 5 {
		t.Errorf("ListSecrets = %d, want 5", len(resp.Secrets))
	}
}

// ===== Sync Service Tests =====

func TestSyncGetSync(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "testuser8", "password123")

	_, err := server.CreateSecret(ctx, &pbv1.CreateSecretRequest{
		Type:     pbv1.SecretType_SECRET_TYPE_NOTE,
		Metadata: "synced note",
		Data:     `{"content":"synced content"}`,
	})
	if err != nil {
		t.Fatalf("CreateSecret failed: %v", err)
	}

	resp, err := server.GetSync(ctx, &pbv1.GetSyncRequest{
		Since: timestamppb.New(time.Now().Add(-time.Hour)),
	})
	if err != nil {
		t.Fatalf("GetSync failed: %v", err)
	}
	if len(resp.Updated) != 1 {
		t.Errorf("GetSync updated = %d, want 1", len(resp.Updated))
	}
}

func TestSyncPostSync(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "testuser10", "password123")

	resp, err := server.PostSync(ctx, &pbv1.PostSyncRequest{
		Secrets: []*pbv1.SyncSecret{
			{
				ClientId: "client-1",
				Type:     pbv1.SecretType_SECRET_TYPE_NOTE,
				Metadata: "post sync note",
				Data:     `{"content":"post sync content"}`,
			},
		},
	})
	if err != nil {
		t.Fatalf("PostSync failed: %v", err)
	}
	if resp.Synced != 1 {
		t.Errorf("PostSync synced = %d, want 1", resp.Synced)
	}
}

func TestSyncPostSyncMultiple(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "testuser11", "password123")

	resp, err := server.PostSync(ctx, &pbv1.PostSyncRequest{
		Secrets: []*pbv1.SyncSecret{
			{ClientId: "c1", Type: pbv1.SecretType_SECRET_TYPE_LOGIN, Metadata: "m1", Data: `{"d":"1"}`},
			{ClientId: "c2", Type: pbv1.SecretType_SECRET_TYPE_NOTE, Metadata: "m2", Data: `{"d":"2"}`},
			{ClientId: "c3", Type: pbv1.SecretType_SECRET_TYPE_CARD, Metadata: "m3", Data: `{"d":"3"}`},
		},
	})
	if err != nil {
		t.Fatalf("PostSync failed: %v", err)
	}
	if resp.Synced != 3 {
		t.Errorf("PostSync synced = %d, want 3", resp.Synced)
	}
}

// ===== Unauthenticated Tests =====

func TestSecretsWithoutAuth(t *testing.T) {
	server, _ := createTestServer()

	ctx := context.Background()
	_, err := server.ListSecrets(ctx, &pbv1.ListSecretsRequest{})
	if err == nil {
		t.Error("ListSecrets without auth should fail")
	}
}

func TestSecretsCreateWithoutAuth(t *testing.T) {
	server, _ := createTestServer()

	ctx := context.Background()
	_, err := server.CreateSecret(ctx, &pbv1.CreateSecretRequest{
		Type:     pbv1.SecretType_SECRET_TYPE_NOTE,
		Metadata: "test",
		Data:     `{"content":"test"}`,
	})
	if err == nil {
		t.Error("CreateSecret without auth should fail")
	}
}

func TestSecretsUpdateNotFound(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "testuser13", "password123")

	_, err := server.UpdateSecret(ctx, &pbv1.UpdateSecretRequest{
		Id:       uuid.New().String(),
		Type:     pbv1.SecretType_SECRET_TYPE_NOTE,
		Metadata: "test",
		Data:     `{"content":"test"}`,
	})
	if err == nil {
		t.Error("UpdateSecret with nonexistent ID should fail")
	}
}

func TestSecretsGetInvalidID(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "testuser14", "password123")

	_, err := server.GetSecret(ctx, &pbv1.GetSecretRequest{
		Id: "invalid-uuid",
	})
	if err == nil {
		t.Error("GetSecret with invalid ID should fail")
	}
}
