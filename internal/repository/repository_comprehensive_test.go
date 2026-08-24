// Package repository provides additional tests for MockStorage edge cases.
package repository

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tradekmv/gophkeeper.git/internal/model"
)

// Test all secret types CRUD in detail
func TestMockStorage_SecretTypeCRUDDetail(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "typedetail", []byte("hash"), []byte("salt"))

	// LoginSecret
	login := &model.LoginSecret{
		BaseSecret: model.BaseSecret{Metadata: "login-detail"},
		Login:      "user@email.com",
		Password:   "secretpass123",
		URL:        "https://example.com/login",
	}
	createdLogin, _ := storage.CreateSecret(ctx, user.ID, login)
	retrievedLogin, _ := storage.GetSecret(ctx, user.ID, createdLogin.GetID())
	if retrievedLogin.GetMetadata() != "login-detail" {
		t.Error("Login metadata mismatch")
	}

	// NoteSecret
	note := &model.NoteSecret{
		BaseSecret: model.BaseSecret{Metadata: "note-detail"},
		Content:    "This is secret note content",
	}
	createdNote, _ := storage.CreateSecret(ctx, user.ID, note)
	retrievedNote, _ := storage.GetSecret(ctx, user.ID, createdNote.GetID())
	if retrievedNote.GetMetadata() != "note-detail" {
		t.Error("Note metadata mismatch")
	}

	// CardSecret
	card := &model.CardSecret{
		BaseSecret: model.BaseSecret{Metadata: "card-detail"},
		Number:     "4111111111111111",
		HolderName: "John Doe",
		ExpiryMM:   "12",
		ExpiryYY:   "25",
		CVV:        "123",
	}
	createdCard, _ := storage.CreateSecret(ctx, user.ID, card)
	retrievedCard, _ := storage.GetSecret(ctx, user.ID, createdCard.GetID())
	if retrievedCard.GetMetadata() != "card-detail" {
		t.Error("Card metadata mismatch")
	}

	// OTPSecret
	otp := &model.OTPSecret{
		BaseSecret: model.BaseSecret{Metadata: "otp-detail"},
		Secret:     "JBSWY3DPEHPK3PXP",
		Issuer:     "GitHub",
	}
	createdOTP, _ := storage.CreateSecret(ctx, user.ID, otp)
	retrievedOTP, _ := storage.GetSecret(ctx, user.ID, createdOTP.GetID())
	if retrievedOTP.GetMetadata() != "otp-detail" {
		t.Error("OTP metadata mismatch")
	}

	// FileSecret
	file := &model.FileSecret{
		BaseSecret: model.BaseSecret{Metadata: "file-detail"},
		Filename:   "secret.pdf",
	}
	createdFile, _ := storage.CreateSecret(ctx, user.ID, file)
	retrievedFile, _ := storage.GetSecret(ctx, user.ID, createdFile.GetID())
	if retrievedFile.GetMetadata() != "file-detail" {
		t.Error("File metadata mismatch")
	}

	// List all
	all, _ := storage.ListSecrets(ctx, user.ID)
	if len(all) != 5 {
		t.Errorf("Total secrets = %d, want 5", len(all))
	}

	// Verify types
	typeCounts := map[model.SecretType]int{}
	for _, s := range all {
		typeCounts[s.SecretType()]++
	}
	if typeCounts[model.TypeLogin] != 1 || typeCounts[model.TypeNote] != 1 ||
		typeCounts[model.TypeCard] != 1 || typeCounts[model.TypeOTP] != 1 || typeCounts[model.TypeFile] != 1 {
		t.Error("Type counts mismatch")
	}
}

// Test ChangesSince with timestamps
func TestMockStorage_ChangesSinceTimestamps(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "changests", []byte("hash"), []byte("salt"))

	// Create secret
	secret := &model.NoteSecret{BaseSecret: model.BaseSecret{Metadata: "ts-test"}, Content: "test"}
	storage.CreateSecret(ctx, user.ID, secret)

	// Very old timestamp - should find
	changes, _ := storage.GetChangesSince(ctx, user.ID, time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC))
	if len(changes) != 1 {
		t.Errorf("Old timestamp: changes = %d, want 1", len(changes))
	}

	// Very future timestamp - should not find
	changes, _ = storage.GetChangesSince(ctx, user.ID, time.Now().Add(100*365*24*time.Hour))
	if len(changes) != 0 {
		t.Errorf("Future timestamp: changes = %d, want 0", len(changes))
	}

	// Recent timestamp - should find
	changes, _ = storage.GetChangesSince(ctx, user.ID, time.Now().Add(-time.Second))
	if len(changes) != 1 {
		t.Errorf("Recent timestamp: changes = %d, want 1", len(changes))
	}
}

// Test large batch operations

// Test mixed type batch

// Test update preserves metadata
func TestMockStorage_UpdateMetadata(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "updatemeta", []byte("hash"), []byte("salt"))

	secret := &model.NoteSecret{BaseSecret: model.BaseSecret{Metadata: "original"}, Content: "orig"}
	created, _ := storage.CreateSecret(ctx, user.ID, secret)
	origCreated := created.GetCreatedAt()

	// Update with new metadata
	updated := &model.NoteSecret{BaseSecret: model.BaseSecret{Metadata: "new-meta"}, Content: "new"}
	result, _ := storage.UpdateSecret(ctx, user.ID, created.GetID(), updated)

	if result.GetMetadata() != "new-meta" {
		t.Error("Metadata not updated")
	}
	if result.GetCreatedAt() != origCreated {
		t.Error("CreatedAt should not change on update")
	}
	if result.GetUpdatedAt() == origCreated {
		t.Error("UpdatedAt should change on update")
	}
}

// Test double delete is safe
func TestMockStorage_DoubleDeleteSafe(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "doubledel", []byte("hash"), []byte("salt"))
	secret := &model.NoteSecret{BaseSecret: model.BaseSecret{Metadata: "del"}, Content: "test"}
	created, _ := storage.CreateSecret(ctx, user.ID, secret)

	// First delete
	err := storage.DeleteSecret(ctx, user.ID, created.GetID())
	if err != nil {
		t.Fatalf("First delete failed: %v", err)
	}

	// Second delete should not error
	err = storage.DeleteSecret(ctx, user.ID, created.GetID())
	if err != nil {
		t.Fatalf("Second delete failed: %v", err)
	}

	// Verify deleted
	secrets, _ := storage.ListSecrets(ctx, user.ID)
	if len(secrets) != 0 {
		t.Errorf("Secrets count = %d, want 0", len(secrets))
	}
}

// Test GetSecret with zero UUID
func TestMockStorage_GetSecretZeroUUID(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "zerouuid", []byte("hash"), []byte("salt"))

	// Create secret
	secret := &model.NoteSecret{BaseSecret: model.BaseSecret{Metadata: "test"}, Content: "test"}
	storage.CreateSecret(ctx, user.ID, secret)

	// Try to get with zero UUID
	result, err := storage.GetSecret(ctx, user.ID, uuid.Nil)
	if err == nil {
		t.Fatal("GetSecret with zero UUID should return error")
	}
	if result != nil {
		t.Error("Result should be nil")
	}
}

// Test Update with zero UUID
func TestMockStorage_UpdateZeroUUID(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "updatezerouuid", []byte("hash"), []byte("salt"))

	secret := &model.NoteSecret{BaseSecret: model.BaseSecret{Metadata: "test"}, Content: "test"}
	result, err := storage.UpdateSecret(ctx, user.ID, uuid.Nil, secret)
	if err == nil {
		t.Fatal("Update with zero UUID should return error")
	}
	if result != nil {
		t.Error("Result should be nil")
	}
}

// Test Delete with zero UUID
func TestMockStorage_DeleteZeroUUID(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	user, _ := storage.CreateUser(ctx, "deletezerouuid", []byte("hash"), []byte("salt"))

	err := storage.DeleteSecret(ctx, user.ID, uuid.Nil)
	if err != nil {
		t.Fatalf("Delete with zero UUID failed: %v", err)
	}
}

// Test ListSecrets for non-existent user
func TestMockStorage_ListSecretsNonExistent(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	secrets, err := storage.ListSecrets(ctx, uuid.New())
	if err != nil {
		t.Fatalf("ListSecrets for non-existent user failed: %v", err)
	}
	if len(secrets) != 0 {
		t.Errorf("Secrets for non-existent user = %d, want 0", len(secrets))
	}
}

// Test GetChangesSince for non-existent user
func TestMockStorage_ChangesSinceNonExistent(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	changes, err := storage.GetChangesSince(ctx, uuid.New(), time.Now())
	if err != nil {
		t.Fatalf("GetChangesSince for non-existent user failed: %v", err)
	}
	if len(changes) != 0 {
		t.Errorf("Changes for non-existent user = %d, want 0", len(changes))
	}
}

// Test BatchCreateSecrets empty slice

// Test BatchGetSecrets empty slice

// Test BatchGetSecrets with non-existent IDs

// Test GetDeletedSince for non-existent user
func TestMockStorage_GetDeletedSinceNonExistent(t *testing.T) {
	storage := NewMockStorage()
	ctx := context.Background()

	deleted, err := storage.GetDeletedSince(ctx, uuid.New(), time.Now())
	if err != nil {
		t.Fatalf("GetDeletedSince non-existent failed: %v", err)
	}
	_ = deleted
}
