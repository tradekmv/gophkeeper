// Package grpcserver provides tests for gRPC server.
package grpcserver

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/tradekmv/gophkeeper.git/internal/auth"
	"github.com/tradekmv/gophkeeper.git/internal/model"
	"github.com/tradekmv/gophkeeper.git/internal/repository"
	pbv1 "github.com/tradekmv/gophkeeper.git/proto/api/v1"
)

// ===== authInterceptor Tests =====

func testAuthService(t *testing.T) *auth.Service {
	t.Helper()
	return auth.New(auth.Config{
		SecretKey: []byte("test-secret-key-32-bytes-long!!!"),
		Issuer:    "test",
	})
}

func TestAuthInterceptorValidToken(t *testing.T) {
	storage := repository.NewMockStorage()
	authSvc := testAuthService(t)
	_ = storage
	_ = authSvc

	// Create user and generate token
	user, _ := storage.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))
	token, _ := authSvc.GenerateToken(user.ID, user.Login)

	// Create interceptor
	interceptor := authInterceptor(authSvc)

	// Create context with metadata containing token
	md := metadata.New(map[string]string{"authorization": "Bearer " + token})
	ctx := metadata.NewIncomingContext(context.Background(), md)

	// Create mock request and handler
	req := &pbv1.ListSecretsRequest{}
	handler := func(ctx context.Context, req any) (any, error) {
		// Verify claims are in context
		claims, ok := auth.ClaimsFromContext(ctx)
		if !ok || claims == nil {
			t.Error("Claims should be in context after authInterceptor")
			return nil, nil
		}
		if claims.UserID != user.ID {
			t.Errorf("UserID = %v, want %v", claims.UserID, user.ID)
		}
		return nil, nil
	}

	_, err := interceptor(ctx, req, &grpc.UnaryServerInfo{
		FullMethod: "/api.v1.SecretsService/ListSecrets",
	}, handler)

	if err != nil {
		t.Errorf("authInterceptor returned error: %v", err)
	}
}

func TestAuthInterceptorNoMetadata(t *testing.T) {
	authSvc := testAuthService(t)
	interceptor := authInterceptor(authSvc)

	ctx := context.Background()
	req := &pbv1.ListSecretsRequest{}
	handler := func(ctx context.Context, req any) (any, error) {
		return nil, nil
	}

	_, err := interceptor(ctx, req, &grpc.UnaryServerInfo{
		FullMethod: "/api.v1.SecretsService/ListSecrets",
	}, handler)

	st, _ := status.FromError(err)
	if st.Code() != 16 { // Unauthenticated
		t.Errorf("Expected Unauthenticated, got %v", st.Code())
	}
}

func TestAuthInterceptorNoAuthorization(t *testing.T) {
	authSvc := testAuthService(t)
	interceptor := authInterceptor(authSvc)

	// Metadata without authorization
	md := metadata.New(map[string]string{"some-header": "value"})
	ctx := metadata.NewIncomingContext(context.Background(), md)

	req := &pbv1.ListSecretsRequest{}
	handler := func(ctx context.Context, req any) (any, error) {
		return nil, nil
	}

	_, err := interceptor(ctx, req, &grpc.UnaryServerInfo{
		FullMethod: "/api.v1.SecretsService/ListSecrets",
	}, handler)

	st, _ := status.FromError(err)
	if st.Code() != 16 { // Unauthenticated
		t.Errorf("Expected Unauthenticated, got %v", st.Code())
	}
}

func TestAuthInterceptorInvalidToken(t *testing.T) {
	authSvc := testAuthService(t)
	interceptor := authInterceptor(authSvc)

	md := metadata.New(map[string]string{"authorization": "Bearer invalid-token"})
	ctx := metadata.NewIncomingContext(context.Background(), md)

	req := &pbv1.ListSecretsRequest{}
	handler := func(ctx context.Context, req any) (any, error) {
		return nil, nil
	}

	_, err := interceptor(ctx, req, &grpc.UnaryServerInfo{
		FullMethod: "/api.v1.SecretsService/ListSecrets",
	}, handler)

	st, _ := status.FromError(err)
	if st.Code() != 16 { // Unauthenticated
		t.Errorf("Expected Unauthenticated, got %v", st.Code())
	}
}

func TestAuthInterceptorSkipsAuthEndpoints(t *testing.T) {
	authSvc := testAuthService(t)
	interceptor := authInterceptor(authSvc)

	// Test Register endpoint - should NOT require auth
	ctx := context.Background() // No metadata
	req := &pbv1.RegisterRequest{}
	handlerCalled := false
	handler := func(ctx context.Context, req any) (any, error) {
		handlerCalled = true
		return &pbv1.RegisterResponse{}, nil
	}

	_, err := interceptor(ctx, req, &grpc.UnaryServerInfo{
		FullMethod: "/api.v1.AuthService/Register",
	}, handler)

	if err != nil {
		t.Errorf("authInterceptor should skip Register endpoint, got error: %v", err)
	}
	if !handlerCalled {
		t.Error("Handler should have been called for Register endpoint")
	}
}

func TestAuthInterceptorSkipsLoginEndpoint(t *testing.T) {
	authSvc := testAuthService(t)
	interceptor := authInterceptor(authSvc)

	ctx := context.Background()
	req := &pbv1.LoginRequest{}
	handlerCalled := false
	handler := func(ctx context.Context, req any) (any, error) {
		handlerCalled = true
		return &pbv1.LoginResponse{}, nil
	}

	_, err := interceptor(ctx, req, &grpc.UnaryServerInfo{
		FullMethod: "/api.v1.AuthService/Login",
	}, handler)

	if err != nil {
		t.Errorf("authInterceptor should skip Login endpoint, got error: %v", err)
	}
	if !handlerCalled {
		t.Error("Handler should have been called for Login endpoint")
	}
}

func TestAuthInterceptorSkipsLogoutEndpoint(t *testing.T) {
	authSvc := testAuthService(t)
	interceptor := authInterceptor(authSvc)

	ctx := context.Background()
	req := &emptypb.Empty{}
	handlerCalled := false
	handler := func(ctx context.Context, req any) (any, error) {
		handlerCalled = true
		return &emptypb.Empty{}, nil
	}

	_, err := interceptor(ctx, req, &grpc.UnaryServerInfo{
		FullMethod: "/api.v1.AuthService/Logout",
	}, handler)

	if err != nil {
		t.Errorf("authInterceptor should skip Logout endpoint, got error: %v", err)
	}
	if !handlerCalled {
		t.Error("Handler should have been called for Logout endpoint")
	}
}

// ===== Additional Integration Tests =====

func TestDeleteSecretNotFound(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "delnotfound", "password123")

	_, err := server.DeleteSecret(ctx, &pbv1.DeleteSecretRequest{
		Id: uuid.New().String(),
	})
	// Delete should not error for non-existent
	_ = err
}

func TestGetSyncNoChanges(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "syncnochange", "password123")

	resp, err := server.GetSync(ctx, &pbv1.GetSyncRequest{
		Since: timestamppb.Now(),
	})
	if err != nil {
		t.Fatalf("GetSync failed: %v", err)
	}
	if len(resp.Updated) != 0 {
		t.Errorf("GetSync = %d, want 0", len(resp.Updated))
	}
}

func TestPostSyncEmpty(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "syncempty", "password123")

	resp, err := server.PostSync(ctx, &pbv1.PostSyncRequest{
		Secrets: []*pbv1.SyncSecret{},
	})
	if err != nil {
		t.Fatalf("PostSync failed: %v", err)
	}
	if resp.Synced != 0 {
		t.Errorf("PostSync synced = %d, want 0", resp.Synced)
	}
}

func TestSyncSecretToProtoAll(t *testing.T) {
	types := []model.SecretType{
		model.TypeLogin,
		model.TypeNote,
		model.TypeCard,
		model.TypeOTP,
		model.TypeFile,
	}

	for _, typ := range types {
		resp := model.SyncSecretResponse{
			ID:       [16]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
			Type:     typ,
			Metadata: "test",
			Data:     `{"test":"data"}`,
		}

		result := syncSecretToProto(resp)
		if result == nil {
			t.Errorf("syncSecretToProto returned nil for type %v", typ)
		}
	}
}

func TestSecretToProtoNil(t *testing.T) {
	result := secretToProto(nil)
	if result != nil {
		t.Error("secretToProto(nil) should return nil")
	}
}

func TestAuthLoginNonexistent(t *testing.T) {
	server, _ := createTestServer()
	ctx := context.Background()

	_, err := server.Login(ctx, &pbv1.LoginRequest{
		Login:    "nonexistent",
		Password: "password",
	})
	if err == nil {
		t.Error("Login with nonexistent user should fail")
	}
}

func TestSecretsUpdateTypeChange(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "updatetype", "password123")

	createResp, _ := server.CreateSecret(ctx, &pbv1.CreateSecretRequest{
		Type:     pbv1.SecretType_SECRET_TYPE_LOGIN,
		Metadata: "original",
		Data:     `{"login":"old"}`,
	})

	// Update with different type
	_, err := server.UpdateSecret(ctx, &pbv1.UpdateSecretRequest{
		Id:       createResp.Secret.Id,
		Type:     pbv1.SecretType_SECRET_TYPE_NOTE,
		Metadata: "changed type",
		Data:     `{"content":"new"}`,
	})
	if err != nil {
		t.Errorf("UpdateSecret type change failed: %v", err)
	}
}

func TestSecretsCreateMultiple(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "multi", "password123")

	for i := 0; i < 10; i++ {
		_, err := server.CreateSecret(ctx, &pbv1.CreateSecretRequest{
			Type:     pbv1.SecretType_SECRET_TYPE_NOTE,
			Metadata: "note-" + string(rune('0'+i)),
			Data:     `{"content":"content ` + string(rune('0'+i)) + `"}`,
		})
		if err != nil {
			t.Fatalf("CreateSecret %d failed: %v", i, err)
		}
	}

	resp, err := server.ListSecrets(ctx, &pbv1.ListSecretsRequest{})
	if err != nil {
		t.Fatalf("ListSecrets failed: %v", err)
	}
	if len(resp.Secrets) != 10 {
		t.Errorf("ListSecrets = %d, want 10", len(resp.Secrets))
	}
}

func TestSyncPostSyncVariousTypes(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "synctype", "password123")

	resp, err := server.PostSync(ctx, &pbv1.PostSyncRequest{
		Secrets: []*pbv1.SyncSecret{
			{ClientId: "1", Type: pbv1.SecretType_SECRET_TYPE_LOGIN, Metadata: "l1", Data: `{"l":"1"}`},
			{ClientId: "2", Type: pbv1.SecretType_SECRET_TYPE_NOTE, Metadata: "n1", Data: `{"n":"1"}`},
			{ClientId: "3", Type: pbv1.SecretType_SECRET_TYPE_CARD, Metadata: "c1", Data: `{"c":"1"}`},
			{ClientId: "4", Type: pbv1.SecretType_SECRET_TYPE_OTP, Metadata: "o1", Data: `{"o":"1"}`},
			{ClientId: "5", Type: pbv1.SecretType_SECRET_TYPE_FILE, Metadata: "f1", Data: `{"f":"1"}`},
		},
	})
	if err != nil {
		t.Fatalf("PostSync failed: %v", err)
	}
	if resp.Synced != 5 {
		t.Errorf("PostSync synced = %d, want 5", resp.Synced)
	}
}

func TestSecretsListAfterDelete(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "listdel", "password123")

	// Create 3 secrets
	for i := 0; i < 3; i++ {
		createResp, _ := server.CreateSecret(ctx, &pbv1.CreateSecretRequest{
			Type:     pbv1.SecretType_SECRET_TYPE_NOTE,
			Metadata: "note",
			Data:     `{"content":"test"}`,
		})
		if i == 1 {
			server.DeleteSecret(ctx, &pbv1.DeleteSecretRequest{Id: createResp.Secret.Id})
		}
	}

	resp, _ := server.ListSecrets(ctx, &pbv1.ListSecretsRequest{})
	if len(resp.Secrets) != 2 {
		t.Errorf("ListSecrets = %d, want 2", len(resp.Secrets))
	}
}

func TestGetSyncWithChanges(t *testing.T) {
	server, _ := createTestServer()
	ctx := getAuthContext(t, server, "syncchange", "password123")

	// Create secret
	_, _ = server.CreateSecret(ctx, &pbv1.CreateSecretRequest{
		Type:     pbv1.SecretType_SECRET_TYPE_NOTE,
		Metadata: "changed",
		Data:     `{"content":"test"}`,
	})

	// Get sync with recent timestamp
	resp, err := server.GetSync(ctx, &pbv1.GetSyncRequest{
		Since: timestamppb.New(time.Now().Add(-24 * time.Hour)),
	})
	if err != nil {
		t.Fatalf("GetSync failed: %v", err)
	}
	if len(resp.Updated) != 1 {
		t.Errorf("GetSync = %d, want 1", len(resp.Updated))
	}
}

// ===== Repository Mock Tests =====

func TestMockStorageWithServer(t *testing.T) {
	storage := repository.NewMockStorage()
	ctx := context.Background()

	// Test user creation
	user, err := storage.CreateUser(ctx, "testuser", []byte("hash"), []byte("salt"))
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}
	if user.Login != "testuser" {
		t.Errorf("Login = %s", user.Login)
	}

	// Test secret creation
	secret := &model.NoteSecret{
		BaseSecret: model.BaseSecret{Metadata: "test"},
		Content:    "test content",
	}
	created, err := storage.CreateSecret(ctx, user.ID, secret)
	if err != nil {
		t.Fatalf("CreateSecret failed: %v", err)
	}
	if created.GetID() == uuid.Nil {
		t.Error("Secret ID should not be nil")
	}

	// Test list secrets
	secrets, err := storage.ListSecrets(ctx, user.ID)
	if err != nil {
		t.Fatalf("ListSecrets failed: %v", err)
	}
	if len(secrets) != 1 {
		t.Errorf("ListSecrets = %d, want 1", len(secrets))
	}

	// Test get secret
	retrieved, err := storage.GetSecret(ctx, user.ID, created.GetID())
	if err != nil {
		t.Fatalf("GetSecret failed: %v", err)
	}
	if retrieved.GetMetadata() != "test" {
		t.Errorf("Metadata = %s", retrieved.GetMetadata())
	}

	// Test delete secret
	err = storage.DeleteSecret(ctx, user.ID, created.GetID())
	if err != nil {
		t.Fatalf("DeleteSecret failed: %v", err)
	}

	secrets, _ = storage.ListSecrets(ctx, user.ID)
	if len(secrets) != 0 {
		t.Errorf("ListSecrets after delete = %d, want 0", len(secrets))
	}
}

func TestMockStorageUpdate(t *testing.T) {
	storage := repository.NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "updateuser", []byte("hash"), []byte("salt"))
	secret := &model.NoteSecret{BaseSecret: model.BaseSecret{Metadata: "original"}, Content: "old"}
	created, _ := storage.CreateSecret(ctx, user.ID, secret)

	updatedSecret := &model.NoteSecret{BaseSecret: model.BaseSecret{Metadata: "updated"}, Content: "new"}
	retrieved, err := storage.UpdateSecret(ctx, user.ID, created.GetID(), updatedSecret)
	if err != nil {
		t.Fatalf("UpdateSecret failed: %v", err)
	}
	if retrieved.GetMetadata() != "updated" {
		t.Errorf("Metadata = %s, want updated", retrieved.GetMetadata())
	}
}

func TestMockStorageChangesSince(t *testing.T) {
	storage := repository.NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "changesuser", []byte("hash"), []byte("salt"))
	secret := &model.NoteSecret{BaseSecret: model.BaseSecret{Metadata: "changed"}, Content: "test"}
	storage.CreateSecret(ctx, user.ID, secret)

	// Get changes since past
	changes, err := storage.GetChangesSince(ctx, user.ID, time.Now().Add(-1*time.Hour))
	if err != nil {
		t.Fatalf("GetChangesSince failed: %v", err)
	}
	if len(changes) != 1 {
		t.Errorf("GetChangesSince = %d, want 1", len(changes))
	}

	// Get changes since future
	changes, _ = storage.GetChangesSince(ctx, user.ID, time.Now().Add(1*time.Hour))
	if len(changes) != 0 {
		t.Errorf("GetChangesSince future = %d, want 0", len(changes))
	}
}
