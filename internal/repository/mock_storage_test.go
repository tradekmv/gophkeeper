// Package repository provides tests for Storage interface using MockStorage.
package repository

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tradekmv/gophkeeper.git/internal/model"
)

func TestMockStorage_CreateUser(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, err := storage.CreateUser(ctx, "testuser", []byte("hash"), []byte("salt"))
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}
	if user.Login != "testuser" {
		t.Errorf("Login = %s, want testuser", user.Login)
	}
	if len(user.PasswordHash) == 0 {
		t.Error("PasswordHash should not be empty")
	}
	if user.ID == uuid.Nil {
		t.Error("User ID should not be nil")
	}
}

func TestMockStorage_CreateUserMultiple(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		_, err := storage.CreateUser(ctx, "user"+string(rune('0'+i)), []byte("hash"), []byte("salt"))
		if err != nil {
			t.Fatalf("CreateUser %d failed: %v", i, err)
		}
	}
}

func TestMockStorage_GetUserByLogin(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	created, _ := storage.CreateUser(ctx, "getuser", []byte("hash"), []byte("salt"))

	user, err := storage.GetUserByLogin(ctx, "getuser")
	if err != nil {
		t.Fatalf("GetUserByLogin failed: %v", err)
	}
	if user == nil {
		t.Fatal("User should not be nil")
	}
	if user.ID != created.ID {
		t.Errorf("User ID = %v, want %v", user.ID, created.ID)
	}
}

func TestMockStorage_GetUserByLoginNotFound(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, err := storage.GetUserByLogin(ctx, "nonexistent")
	if err == nil {
		t.Fatal("GetUserByLogin should return error for nonexistent login")
	}
	if user != nil {
		t.Error("User should be nil")
	}
}

// ===== Secret Tests =====

func createTestSecret(secretType model.SecretType, metadata string) model.Secret {
	switch secretType {
	case model.TypeLogin:
		return &model.LoginSecret{
			BaseSecret: model.BaseSecret{Metadata: metadata},
			Login:      "testuser",
			Password:   "testpass",
			URL:        "https://example.com",
		}
	case model.TypeNote:
		return &model.NoteSecret{
			BaseSecret: model.BaseSecret{Metadata: metadata},
			Content:    "test content",
		}
	case model.TypeCard:
		return &model.CardSecret{
			BaseSecret: model.BaseSecret{Metadata: metadata},
			Number:     "4111111111111111",
			HolderName: "TEST USER",
			ExpiryMM:   "12",
			ExpiryYY:   "25",
			CVV:        "123",
		}
	case model.TypeOTP:
		return &model.OTPSecret{
			BaseSecret: model.BaseSecret{Metadata: metadata},
			Secret:     "SECRET123",
			Issuer:     "Test",
		}
	default:
		return &model.NoteSecret{
			BaseSecret: model.BaseSecret{Metadata: metadata},
			Content:    "default",
		}
	}
}

func TestMockStorage_CreateSecret(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "secuser", []byte("hash"), []byte("salt"))
	secret := createTestSecret(model.TypeLogin, "test login")

	created, err := storage.CreateSecret(ctx, user.ID, secret)
	if err != nil {
		t.Fatalf("CreateSecret failed: %v", err)
	}
	if created.GetID() == uuid.Nil {
		t.Error("Secret ID should not be nil")
	}
	if created.GetMetadata() != "test login" {
		t.Errorf("Metadata = %s, want test login", created.GetMetadata())
	}
}

func TestMockStorage_CreateSecretMultiple(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "multi", []byte("hash"), []byte("salt"))

	types := []model.SecretType{model.TypeLogin, model.TypeNote, model.TypeCard, model.TypeOTP}
	for i, typ := range types {
		secret := createTestSecret(typ, "secret-"+string(rune('0'+i)))
		_, err := storage.CreateSecret(ctx, user.ID, secret)
		if err != nil {
			t.Fatalf("CreateSecret failed: %v", err)
		}
	}
}

func TestMockStorage_GetSecret(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "getsec", []byte("hash"), []byte("salt"))
	secret := createTestSecret(model.TypeNote, "test note")
	created, _ := storage.CreateSecret(ctx, user.ID, secret)

	retrieved, err := storage.GetSecret(ctx, user.ID, created.GetID())
	if err != nil {
		t.Fatalf("GetSecret failed: %v", err)
	}
	if retrieved == nil {
		t.Fatal("Secret should not be nil")
	}
	if retrieved.GetMetadata() != "test note" {
		t.Errorf("Metadata = %s, want test note", retrieved.GetMetadata())
	}
}

func TestMockStorage_GetSecretNotFound(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "notfound", []byte("hash"), []byte("salt"))

	secret, err := storage.GetSecret(ctx, user.ID, uuid.New())
	if err == nil {
		t.Fatal("GetSecret should return error for nonexistent ID")
	}
	if secret != nil {
		t.Error("Secret should be nil")
	}
}

func TestMockStorage_GetSecretWrongUser(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user1, _ := storage.CreateUser(ctx, "user1", []byte("hash"), []byte("salt"))
	user2, _ := storage.CreateUser(ctx, "user2", []byte("hash"), []byte("salt"))
	secret := createTestSecret(model.TypeLogin, "private")
	created, _ := storage.CreateSecret(ctx, user1.ID, secret)

	// User2 tries to get user1's secret
	retrieved, err := storage.GetSecret(ctx, user2.ID, created.GetID())
	if err == nil {
		t.Fatal("GetSecret should return error for wrong user")
	}
	if retrieved != nil {
		t.Error("User should not see other user's secrets")
	}
}

func TestMockStorage_ListSecrets(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "list", []byte("hash"), []byte("salt"))

	for i := 0; i < 3; i++ {
		secret := createTestSecret(model.TypeNote, "note-"+string(rune('0'+i)))
		storage.CreateSecret(ctx, user.ID, secret)
	}

	secrets, err := storage.ListSecrets(ctx, user.ID)
	if err != nil {
		t.Fatalf("ListSecrets failed: %v", err)
	}
	if len(secrets) != 3 {
		t.Errorf("ListSecrets = %d, want 3", len(secrets))
	}
}

func TestMockStorage_ListSecretsEmpty(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "empty", []byte("hash"), []byte("salt"))

	secrets, err := storage.ListSecrets(ctx, user.ID)
	if err != nil {
		t.Fatalf("ListSecrets failed: %v", err)
	}
	if len(secrets) != 0 {
		t.Errorf("ListSecrets = %d, want 0", len(secrets))
	}
}

func TestMockStorage_ListSecretsWrongUser(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user1, _ := storage.CreateUser(ctx, "luser1", []byte("hash"), []byte("salt"))
	user2, _ := storage.CreateUser(ctx, "luser2", []byte("hash"), []byte("salt"))
	secret := createTestSecret(model.TypeLogin, "user1 secret")
	storage.CreateSecret(ctx, user1.ID, secret)

	secrets, err := storage.ListSecrets(ctx, user2.ID)
	if err != nil {
		t.Fatalf("ListSecrets failed: %v", err)
	}
	if len(secrets) != 0 {
		t.Error("User should not see other user's secrets")
	}
}

func TestMockStorage_UpdateSecret(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "update", []byte("hash"), []byte("salt"))
	secret := createTestSecret(model.TypeLogin, "original")
	created, _ := storage.CreateSecret(ctx, user.ID, secret)

	updatedSecret := createTestSecret(model.TypeLogin, "updated")
	retrieved, err := storage.UpdateSecret(ctx, user.ID, created.GetID(), updatedSecret)
	if err != nil {
		t.Fatalf("UpdateSecret failed: %v", err)
	}
	if retrieved.GetMetadata() != "updated" {
		t.Errorf("Metadata = %s, want updated", retrieved.GetMetadata())
	}
}

func TestMockStorage_UpdateSecretNotFound(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "upnotfound", []byte("hash"), []byte("salt"))
	secret := createTestSecret(model.TypeNote, "test")

	updated, err := storage.UpdateSecret(ctx, user.ID, uuid.New(), secret)
	if err == nil {
		t.Fatal("UpdateSecret should return error for nonexistent secret")
	}
	if updated != nil {
		t.Error("Update should return nil")
	}
}

func TestMockStorage_DeleteSecret(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "delete", []byte("hash"), []byte("salt"))
	secret := createTestSecret(model.TypeNote, "to delete")
	created, _ := storage.CreateSecret(ctx, user.ID, secret)

	err := storage.DeleteSecret(ctx, user.ID, created.GetID())
	if err != nil {
		t.Fatalf("DeleteSecret failed: %v", err)
	}

	// Verify deleted
	retrieved, _ := storage.GetSecret(ctx, user.ID, created.GetID())
	if retrieved != nil {
		t.Error("Secret should be deleted")
	}
}

func TestMockStorage_DeleteSecretNotFound(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "delnotfound", []byte("hash"), []byte("salt"))

	err := storage.DeleteSecret(ctx, user.ID, uuid.New())
	if err != nil {
		t.Fatalf("DeleteSecret failed: %v", err)
	}
}

func TestMockStorage_GetDeletedSince(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "delsince", []byte("hash"), []byte("salt"))

	deleted, err := storage.GetDeletedSince(ctx, user.ID, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("GetDeletedSince failed: %v", err)
	}
	// Mock returns nil for deleted
	if deleted != nil {
		t.Error("Deleted should be nil in mock")
	}
}

func TestMockStorage_GetChangesSince(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "changes", []byte("hash"), []byte("salt"))
	secret := createTestSecret(model.TypeNote, "changed")
	storage.CreateSecret(ctx, user.ID, secret)

	changes, err := storage.GetChangesSince(ctx, user.ID, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("GetChangesSince failed: %v", err)
	}
	if len(changes) != 1 {
		t.Errorf("GetChangesSince = %d, want 1", len(changes))
	}
}

func TestMockStorage_GetChangesSinceNoChanges(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "nochanges", []byte("hash"), []byte("salt"))

	changes, err := storage.GetChangesSince(ctx, user.ID, time.Now())
	if err != nil {
		t.Fatalf("GetChangesSince failed: %v", err)
	}
	if len(changes) != 0 {
		t.Errorf("GetChangesSince = %d, want 0", len(changes))
	}
}

func TestMockStorage_Close(t *testing.T) {
	storage := NewMockStorage()

	err := storage.Close()
	if err != nil {
		t.Errorf("Close failed: %v", err)
	}
}

func TestMockStorage_Ping(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	err := storage.Ping(ctx)
	if err != nil {
		t.Errorf("Ping failed: %v", err)
	}
}

func TestMockStorage_Reset(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	storage.CreateUser(ctx, "reset1", []byte("hash"), []byte("salt"))
	storage.CreateUser(ctx, "reset2", []byte("hash"), []byte("salt"))

	storage.Reset()

	user, _ := storage.GetUserByLogin(ctx, "reset1")
	if user != nil {
		t.Error("User should be deleted after reset")
	}
}

// ===== Concurrent Access Tests =====

func TestMockStorage_ConcurrentWrites(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "concurrent", []byte("hash"), []byte("salt"))

	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(idx int) {
			secret := createTestSecret(model.TypeNote, "note-"+string(rune('0'+idx)))
			storage.CreateSecret(ctx, user.ID, secret)
			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	secrets, _ := storage.ListSecrets(ctx, user.ID)
	if len(secrets) != 10 {
		t.Errorf("ListSecrets = %d, want 10", len(secrets))
	}
}

func TestMockStorage_ConcurrentReads(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "readconcurrent", []byte("hash"), []byte("salt"))
	secret := createTestSecret(model.TypeLogin, "shared")
	created, _ := storage.CreateSecret(ctx, user.ID, secret)

	done := make(chan interface{}, 10)
	for i := 0; i < 10; i++ {
		go func() {
			retrieved, err := storage.GetSecret(ctx, user.ID, created.GetID())
			if err != nil {
				done <- err
			} else {
				done <- retrieved
			}
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}

// ===== AddSecret Test =====

func TestMockStorage_AddSecret(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "addsecret", []byte("hash"), []byte("salt"))
	secret := createTestSecret(model.TypeOTP, "added secret")

	storage.AddSecret(user.ID, secret)

	secrets, _ := storage.ListSecrets(ctx, user.ID)
	if len(secrets) != 1 {
		t.Errorf("ListSecrets = %d, want 1", len(secrets))
	}
}

func TestMockSecret_Setters(t *testing.T) {
	secret := &MockSecret{}

	secret.SetID(uuid.New())
	secret.SetUserID(uuid.New())
	secret.SetCreatedAt(time.Now())
	secret.SetUpdatedAt(time.Now())
	secret.SetMetadata("test metadata")

	if secret.GetID() == uuid.Nil {
		t.Error("SetID should set ID")
	}
	if secret.GetUserID() == uuid.Nil {
		t.Error("SetUserID should set UserID")
	}
	if secret.GetCreatedAt().IsZero() {
		t.Error("SetCreatedAt should set CreatedAt")
	}
	if secret.GetUpdatedAt().IsZero() {
		t.Error("SetUpdatedAt should set UpdatedAt")
	}
	if secret.GetMetadata() != "test metadata" {
		t.Errorf("GetMetadata = %s, want test metadata", secret.GetMetadata())
	}
}
