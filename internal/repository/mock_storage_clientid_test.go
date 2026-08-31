// Package repository provides tests for MockStorage ClientID functionality.
package repository

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/tradekmv/gophkeeper.git/internal/model"
)

func TestMockStorageGetClientID(t *testing.T) {
	storage := NewMockStorage()
	user, _ := storage.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	// Create a secret
	secret := &MockSecret{
		id:         uuid.New(),
		userID:     user.ID,
		clientID:   "test-client-123",
		secretType: model.TypeLogin,
		metadata:   "test",
	}
	storage.AddSecret(user.ID, secret)

	// Get the secret
	secrets, err := storage.ListSecrets(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("ListSecrets failed: %v", err)
	}

	if len(secrets) != 1 {
		t.Fatalf("Expected 1 secret, got %d", len(secrets))
	}

	// Verify client ID
	if secrets[0].GetClientID() != "test-client-123" {
		t.Errorf("GetClientID = %s, want test-client-123", secrets[0].GetClientID())
	}
}

func TestMockStorageSetClientID(t *testing.T) {
	secret := &MockSecret{}
	secret.SetClientID("new-client-id")

	if secret.GetClientID() != "new-client-id" {
		t.Errorf("GetClientID = %s, want new-client-id", secret.GetClientID())
	}
}

func TestMockStorageUpsertSecretNew(t *testing.T) {
	storage := NewMockStorage()
	user, _ := storage.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	secret := &MockSecret{
		id:         uuid.New(),
		userID:     user.ID,
		clientID:   "client-1",
		secretType: model.TypeNote,
		metadata:   "note1",
	}

	created, isNew, err := storage.UpsertSecret(context.Background(), user.ID, secret)
	if err != nil {
		t.Fatalf("UpsertSecret failed: %v", err)
	}

	if !isNew {
		t.Error("First insert should return isNew=true")
	}

	if created.GetClientID() != "client-1" {
		t.Errorf("Created secret clientID = %s", created.GetClientID())
	}
}

func TestMockStorageUpsertSecretUpdate(t *testing.T) {
	storage := NewMockStorage()
	user, _ := storage.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	// First insert
	secret1 := &MockSecret{
		id:         uuid.New(),
		userID:     user.ID,
		clientID:   "client-1",
		secretType: model.TypeNote,
		metadata:   "original",
	}
	storage.UpsertSecret(context.Background(), user.ID, secret1)

	// Update with same client_id
	secret2 := &MockSecret{
		id:         uuid.New(),
		userID:     user.ID,
		clientID:   "client-1",
		secretType: model.TypeNote,
		metadata:   "updated",
	}
	updated, isNew, err := storage.UpsertSecret(context.Background(), user.ID, secret2)
	if err != nil {
		t.Fatalf("UpsertSecret update failed: %v", err)
	}

	if isNew {
		t.Error("Update should return isNew=false")
	}

	// Should have only one secret
	secrets, _ := storage.ListSecrets(context.Background(), user.ID)
	if len(secrets) != 1 {
		t.Errorf("Expected 1 secret after update, got %d", len(secrets))
	}

	// Metadata should be updated
	if updated.GetMetadata() != "updated" {
		t.Errorf("Metadata = %s, want updated", updated.GetMetadata())
	}
}

func TestMockStorageUpsertSecretWithoutClientID(t *testing.T) {
	storage := NewMockStorage()
	user, _ := storage.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	// Insert without client_id
	secret := &MockSecret{
		id:         uuid.New(),
		userID:     user.ID,
		clientID:   "", // empty client_id
		secretType: model.TypeNote,
		metadata:   "note1",
	}

	created, isNew, err := storage.UpsertSecret(context.Background(), user.ID, secret)
	if err != nil {
		t.Fatalf("UpsertSecret failed: %v", err)
	}

	if !isNew {
		t.Error("Insert without client_id should always create new")
	}

	// Insert another without client_id - should create new
	secret2 := &MockSecret{
		id:         uuid.New(),
		userID:     user.ID,
		clientID:   "",
		secretType: model.TypeNote,
		metadata:   "note2",
	}
	created2, isNew2, _ := storage.UpsertSecret(context.Background(), user.ID, secret2)

	if !isNew2 {
		t.Error("Second insert without client_id should also create new")
	}

	// Should have 2 secrets
	secrets, _ := storage.ListSecrets(context.Background(), user.ID)
	if len(secrets) != 2 {
		t.Errorf("Expected 2 secrets, got %d", len(secrets))
	}

	_ = created  // suppress unused
	_ = created2 // suppress unused
}
