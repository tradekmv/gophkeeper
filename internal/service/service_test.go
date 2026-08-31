// Package service provides tests for business logic.
package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tradekmv/gophkeeper.git/internal/model"
)

// MockStorage implements repository.Storage for testing.
type MockStorage struct {
	users   map[string]*model.User
	secrets map[uuid.UUID]model.Secret
	byUser  map[uuid.UUID][]model.Secret
}

func NewMockStorage() *MockStorage {
	return &MockStorage{
		users:   make(map[string]*model.User),
		secrets: make(map[uuid.UUID]model.Secret),
		byUser:  make(map[uuid.UUID][]model.Secret),
	}
}

func (m *MockStorage) CreateUser(ctx context.Context, login string, passwordHash, salt []byte) (*model.User, error) {
	if _, exists := m.users[login]; exists {
		return nil, model.ErrUserExists
	}
	user := &model.User{
		ID:           uuid.New(),
		Login:        login,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now(),
	}
	m.users[login] = user
	return user, nil
}

func (m *MockStorage) GetUserByLogin(ctx context.Context, login string) (*model.User, error) {
	if user, ok := m.users[login]; ok {
		return user, nil
	}
	return nil, model.ErrUnauthorized
}

func (m *MockStorage) GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	for _, user := range m.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, model.ErrUnauthorized
}

func (m *MockStorage) CreateSecret(ctx context.Context, userID uuid.UUID, secret model.Secret) (model.Secret, error) {
	m.secrets[secret.GetID()] = secret
	m.byUser[userID] = append(m.byUser[userID], secret)
	return secret, nil
}

func (m *MockStorage) GetSecret(ctx context.Context, userID, secretID uuid.UUID) (model.Secret, error) {
	if secret, ok := m.secrets[secretID]; ok && secret.GetUserID() == userID {
		return secret, nil
	}
	return nil, model.ErrSecretNotFound
}

func (m *MockStorage) ListSecrets(ctx context.Context, userID uuid.UUID) ([]model.Secret, error) {
	return m.byUser[userID], nil
}

func (m *MockStorage) UpdateSecret(ctx context.Context, userID, secretID uuid.UUID, secret model.Secret) (model.Secret, error) {
	if _, ok := m.secrets[secretID]; !ok {
		return nil, model.ErrSecretNotFound
	}
	m.secrets[secretID] = secret
	return secret, nil
}

func (m *MockStorage) DeleteSecret(ctx context.Context, userID, secretID uuid.UUID) error {
	if _, ok := m.secrets[secretID]; !ok {
		return model.ErrSecretNotFound
	}
	delete(m.secrets, secretID)
	return nil
}

func (m *MockStorage) GetChangesSince(ctx context.Context, userID uuid.UUID, since time.Time) ([]model.Secret, error) {
	var result []model.Secret
	for _, secret := range m.byUser[userID] {
		if secret.GetUpdatedAt().After(since) {
			result = append(result, secret)
		}
	}
	return result, nil
}

func (m *MockStorage) GetDeletedSince(ctx context.Context, userID uuid.UUID, since time.Time) ([]string, error) {
	return []string{}, nil
}

func (m *MockStorage) UpsertSecret(ctx context.Context, userID uuid.UUID, secret model.Secret) (model.Secret, bool, error) {
	s, err := m.CreateSecret(ctx, userID, secret)
	return s, true, err
}

func (m *MockStorage) BatchGetSecrets(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) ([]model.Secret, error) {
	var result []model.Secret
	for _, id := range ids {
		if secret, ok := m.secrets[id]; ok && secret.GetUserID() == userID {
			result = append(result, secret)
		}
	}
	return result, nil
}

func (m *MockStorage) Close() error {
	return nil
}

func (m *MockStorage) Ping(ctx context.Context) error {
	return nil
}

func TestServiceNew(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)
	if svc == nil {
		t.Error("New() returned nil")
	}
}

func TestServiceCreateUser(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, err := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}

	if user.Login != "testuser" {
		t.Errorf("CreateUser().Login = %s, want testuser", user.Login)
	}
}

func TestServiceCreateUserDuplicate(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	_, err := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}

	_, err = svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))
	if err != model.ErrUserExists {
		t.Errorf("CreateUser() duplicate error = %v, want %v", err, model.ErrUserExists)
	}
}

func TestServiceGetUserByLogin(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	_, err := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}

	user, err := storage.GetUserByLogin(context.Background(), "testuser")
	if err != nil {
		t.Fatalf("GetUserByLogin() error = %v", err)
	}

	if user.Login != "testuser" {
		t.Errorf("GetUserByLogin().Login = %s, want testuser", user.Login)
	}
}

func TestServiceGetSecret(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))
	secret := &model.NoteSecret{
		BaseSecret: model.BaseSecret{
			ID:        uuid.New(),
			UserID:    user.ID,
			Metadata:  "test",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Content: "content",
	}

	created, _ := storage.CreateSecret(context.Background(), user.ID, secret)

	result, err := svc.GetSecret(context.Background(), user.ID, created.GetID())
	if err != nil {
		t.Fatalf("GetSecret() error = %v", err)
	}

	if result.GetID() != created.GetID() {
		t.Errorf("GetSecret().ID = %v, want %v", result.GetID(), created.GetID())
	}
}

func TestServiceGetSecretNotFound(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	_, err := svc.GetSecret(context.Background(), user.ID, uuid.New())
	if err != model.ErrSecretNotFound {
		t.Errorf("GetSecret() error = %v, want %v", err, model.ErrSecretNotFound)
	}
}

func TestServiceListSecrets(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	// Create multiple secrets
	for i := 0; i < 3; i++ {
		secret := &model.NoteSecret{
			BaseSecret: model.BaseSecret{
				ID:        uuid.New(),
				UserID:    user.ID,
				Metadata:  "note",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			Content: "content",
		}
		storage.CreateSecret(context.Background(), user.ID, secret)
	}

	secrets, err := svc.ListSecrets(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("ListSecrets() error = %v", err)
	}

	if len(secrets) != 3 {
		t.Errorf("ListSecrets() count = %d, want 3", len(secrets))
	}
}

func TestServiceDeleteSecret(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	secret := &model.NoteSecret{
		BaseSecret: model.BaseSecret{
			ID:        uuid.New(),
			UserID:    user.ID,
			Metadata:  "test",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Content: "content",
	}

	created, _ := storage.CreateSecret(context.Background(), user.ID, secret)

	err := svc.DeleteSecret(context.Background(), user.ID, created.GetID())
	if err != nil {
		t.Fatalf("DeleteSecret() error = %v", err)
	}

	// Verify deleted
	_, err = svc.GetSecret(context.Background(), user.ID, created.GetID())
	if err != model.ErrSecretNotFound {
		t.Errorf("GetSecret() after delete = %v, want %v", err, model.ErrSecretNotFound)
	}
}

func TestSyncServiceNew(t *testing.T) {
	storage := NewMockStorage()
	syncSvc := NewSyncService(storage)

	if syncSvc == nil {
		t.Error("NewSyncService() returned nil")
	}
}

func TestSyncServiceGetChanges(t *testing.T) {
	storage := NewMockStorage()
	syncSvc := NewSyncService(storage)

	user, _ := storage.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	secret := &model.NoteSecret{
		BaseSecret: model.BaseSecret{
			ID:        uuid.New(),
			UserID:    user.ID,
			Metadata:  "test",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Content: "content",
	}
	storage.CreateSecret(context.Background(), user.ID, secret)

	since := time.Now().Add(-1 * time.Hour)
	changes, err := syncSvc.GetChanges(context.Background(), user.ID, since)
	if err != nil {
		t.Fatalf("GetChanges() error = %v", err)
	}

	if len(changes.Updated) != 1 {
		t.Errorf("GetChanges().Updated count = %d, want 1", len(changes.Updated))
	}
}

func TestSyncServiceGetChangesEmpty(t *testing.T) {
	storage := NewMockStorage()
	syncSvc := NewSyncService(storage)

	user, _ := storage.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	future := time.Now().Add(1 * time.Hour)
	changes, err := syncSvc.GetChanges(context.Background(), user.ID, future)
	if err != nil {
		t.Fatalf("GetChanges() error = %v", err)
	}

	if len(changes.Updated) != 0 {
		t.Errorf("GetChanges().Updated count = %d, want 0", len(changes.Updated))
	}
}

func TestSyncServicePostChanges(t *testing.T) {
	storage := NewMockStorage()
	syncSvc := NewSyncService(storage)

	user, _ := storage.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	secrets := []model.SyncSecret{
		{ClientID: uuid.New().String(), Type: model.TypeNote, Metadata: "note1", Data: "content1"},
	}

	req := model.SyncRequest{Secrets: secrets}
	result, err := syncSvc.PostChanges(context.Background(), user.ID, req)
	if err != nil {
		t.Fatalf("PostChanges() error = %v", err)
	}

	if result.Synced != 1 {
		t.Errorf("PostChanges().Synced = %d, want 1", result.Synced)
	}
}

func TestCreateSecretFromRequest(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	tests := []struct {
		name string
		req  model.SecretRequest
		want model.SecretType
	}{
		{"login", model.SecretRequest{Type: model.TypeLogin, Metadata: "login", Data: ""}, model.TypeLogin},
		{"note", model.SecretRequest{Type: model.TypeNote, Metadata: "note", Data: "content"}, model.TypeNote},
		{"card", model.SecretRequest{Type: model.TypeCard, Metadata: "card"}, model.TypeCard},
		{"file", model.SecretRequest{Type: model.TypeFile, Metadata: "file"}, model.TypeFile},
		{"otp", model.SecretRequest{Type: model.TypeOTP, Metadata: "otp"}, model.TypeOTP},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			secret, err := svc.CreateSecretFromRequest(context.Background(), user.ID, tt.req)
			if err != nil {
				t.Fatalf("CreateSecretFromRequest() error = %v", err)
			}

			if secret.SecretType() != tt.want {
				t.Errorf("CreateSecretFromRequest().SecretType() = %v, want %v", secret.SecretType(), tt.want)
			}
		})
	}
}

func TestUpdateSecretFromRequest(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	// Create original
	original, _ := svc.CreateSecretFromRequest(context.Background(), user.ID, model.SecretRequest{
		Type: model.TypeNote, Metadata: "original",
	})

	// Update
	updated, err := svc.UpdateSecretFromRequest(context.Background(), user.ID, original.GetID(), model.SecretRequest{
		Type: model.TypeNote, Metadata: "updated",
	})
	if err != nil {
		t.Fatalf("UpdateSecretFromRequest() error = %v", err)
	}

	if updated.GetMetadata() != "updated" {
		t.Errorf("UpdateSecretFromRequest().Metadata = %s, want updated", updated.GetMetadata())
	}
}

func TestCreateSecretFromRequestLogin(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	secret, err := svc.CreateSecretFromRequest(context.Background(), user.ID, model.SecretRequest{
		Type:     model.TypeLogin,
		Metadata: "login secret",
		Data:     `{"login":"user","password":"pass","url":"http://example.com"}`,
	})
	if err != nil {
		t.Fatalf("CreateSecretFromRequest() error = %v", err)
	}

	if secret.SecretType() != model.TypeLogin {
		t.Errorf("SecretType = %s", secret.SecretType())
	}
}

func TestCreateSecretFromRequestCard(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	secret, err := svc.CreateSecretFromRequest(context.Background(), user.ID, model.SecretRequest{
		Type:     model.TypeCard,
		Metadata: "card secret",
		Data:     `{"number":"4111111111111111","holder_name":"John","expiry_mm":"12","expiry_yy":"25","cvv":"123"}`,
	})
	if err != nil {
		t.Fatalf("CreateSecretFromRequest() error = %v", err)
	}

	if secret.SecretType() != model.TypeCard {
		t.Errorf("SecretType = %s", secret.SecretType())
	}
}

func TestCreateSecretFromRequestFile(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	secret, err := svc.CreateSecretFromRequest(context.Background(), user.ID, model.SecretRequest{
		Type:     model.TypeFile,
		Metadata: "file secret",
		Data:     `{"filename":"test.pdf","mime":"application/pdf","size":1024}`,
	})
	if err != nil {
		t.Fatalf("CreateSecretFromRequest() error = %v", err)
	}

	if secret.SecretType() != model.TypeFile {
		t.Errorf("SecretType = %s", secret.SecretType())
	}
}

func TestCreateSecretFromRequestOTP(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	secret, err := svc.CreateSecretFromRequest(context.Background(), user.ID, model.SecretRequest{
		Type:     model.TypeOTP,
		Metadata: "otp secret",
		Data:     `{"secret":"JBSWY3DPEHPK3PXP","type":"totp","digits":6,"period":30,"issuer":"Example","account":"user@example.com"}`,
	})
	if err != nil {
		t.Fatalf("CreateSecretFromRequest() error = %v", err)
	}

	if secret.SecretType() != model.TypeOTP {
		t.Errorf("SecretType = %s", secret.SecretType())
	}
}

func TestUpdateSecretFromRequestLogin(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	original, _ := svc.CreateSecretFromRequest(context.Background(), user.ID, model.SecretRequest{
		Type: model.TypeLogin,
		Data: `{"login":"olduser","password":"oldpass"}`,
	})

	updated, err := svc.UpdateSecretFromRequest(context.Background(), user.ID, original.GetID(), model.SecretRequest{
		Type: model.TypeLogin,
		Data: `{"login":"newuser","password":"newpass"}`,
	})
	if err != nil {
		t.Fatalf("UpdateSecretFromRequest() error = %v", err)
	}

	if updated.GetMetadata() != "" {
		t.Errorf("Metadata = %s", updated.GetMetadata())
	}
}

func TestUpdateSecretFromRequestCard(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	original, _ := svc.CreateSecretFromRequest(context.Background(), user.ID, model.SecretRequest{
		Type: model.TypeCard,
		Data: `{"number":"4111111111111111"}`,
	})

	_, err := svc.UpdateSecretFromRequest(context.Background(), user.ID, original.GetID(), model.SecretRequest{
		Type: model.TypeCard,
		Data: `{"number":"4222222222222222"}`,
	})
	if err != nil {
		t.Fatalf("UpdateSecretFromRequest() error = %v", err)
	}
}

func TestUpdateSecretFromRequestOTP(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	original, _ := svc.CreateSecretFromRequest(context.Background(), user.ID, model.SecretRequest{
		Type: model.TypeOTP,
		Data: `{"secret":"OLD","digits":6}`,
	})

	_, err := svc.UpdateSecretFromRequest(context.Background(), user.ID, original.GetID(), model.SecretRequest{
		Type: model.TypeOTP,
		Data: `{"secret":"NEW","digits":8}`,
	})
	if err != nil {
		t.Fatalf("UpdateSecretFromRequest() error = %v", err)
	}
}

func TestUpdateSecretFromRequestFile(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	original, _ := svc.CreateSecretFromRequest(context.Background(), user.ID, model.SecretRequest{
		Type: model.TypeFile,
		Data: `{"filename":"old.pdf"}`,
	})

	_, err := svc.UpdateSecretFromRequest(context.Background(), user.ID, original.GetID(), model.SecretRequest{
		Type: model.TypeFile,
		Data: `{"filename":"new.pdf","size":2048}`,
	})
	if err != nil {
		t.Fatalf("UpdateSecretFromRequest() error = %v", err)
	}
}

func TestSyncServicePostChangesMultiple(t *testing.T) {
	storage := NewMockStorage()
	syncSvc := NewSyncService(storage)

	user, _ := storage.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	secrets := []model.SyncSecret{
		{Type: model.TypeLogin, Metadata: "login1", Data: `{"login":"u1"}`},
		{Type: model.TypeNote, Metadata: "note1", Data: "content1"},
		{Type: model.TypeCard, Metadata: "card1", Data: `{"number":"1234"}`},
	}

	req := model.SyncRequest{Secrets: secrets}
	result, err := syncSvc.PostChanges(context.Background(), user.ID, req)
	if err != nil {
		t.Fatalf("PostChanges() error = %v", err)
	}

	if result.Synced != 3 {
		t.Errorf("PostChanges().Synced = %d, want 3", result.Synced)
	}
}

func TestSyncServiceGetChangesDeleted(t *testing.T) {
	storage := NewMockStorage()
	syncSvc := NewSyncService(storage)

	user, _ := storage.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	changes, err := syncSvc.GetChanges(context.Background(), user.ID, time.Now().Add(-1*time.Hour))
	if err != nil {
		t.Fatalf("GetChanges() error = %v", err)
	}

	if len(changes.Deleted) != 0 {
		t.Errorf("Deleted count = %d", len(changes.Deleted))
	}
}

func TestServiceAuthenticate(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	// Create user
	svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	// Authenticate - this tests the service method
	// Note: Authenticate requires proper password verification
	_, err := svc.Authenticate(context.Background(), "testuser", "password")
	if err == nil {
		t.Error("Authenticate should fail with wrong password")
	}
}

func TestServiceGetUserByID(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	result, err := storage.GetUserByID(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("GetUserByID() error = %v", err)
	}

	if result.Login != "testuser" {
		t.Errorf("Login = %s", result.Login)
	}
}

func TestServiceGetUserByLoginNotFound(t *testing.T) {
	storage := NewMockStorage()

	_, err := storage.GetUserByLogin(context.Background(), "nonexistent")
	if err != model.ErrUnauthorized {
		t.Errorf("GetUserByLogin() error = %v", err)
	}
}

func TestServiceGetUserByIDNotFound(t *testing.T) {
	storage := NewMockStorage()

	_, err := storage.GetUserByID(context.Background(), uuid.New())
	if err != model.ErrUnauthorized {
		t.Errorf("GetUserByID() error = %v", err)
	}
}

func TestDeleteSecretNotFound(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	err := svc.DeleteSecret(context.Background(), user.ID, uuid.New())
	if err != model.ErrSecretNotFound {
		t.Errorf("DeleteSecret() error = %v", err)
	}
}

func TestUpdateSecretNotFound(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	secret := &model.NoteSecret{
		BaseSecret: model.BaseSecret{
			ID:       uuid.New(),
			UserID:   user.ID,
			Metadata: "test",
		},
	}

	_, err := storage.UpdateSecret(context.Background(), user.ID, uuid.New(), secret)
	if err != model.ErrSecretNotFound {
		t.Errorf("UpdateSecret() error = %v", err)
	}
}

func TestListSecretsEmpty(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	secrets, err := svc.ListSecrets(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("ListSecrets() error = %v", err)
	}

	if len(secrets) != 0 {
		t.Errorf("ListSecrets() count = %d", len(secrets))
	}
}

func TestUpdateSecretFromRequestMerge(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	// Create with full data
	original, _ := svc.CreateSecretFromRequest(context.Background(), user.ID, model.SecretRequest{
		Type:     model.TypeLogin,
		Metadata: "original",
		Data:     `{"login":"user1","password":"pass1","url":"http://old.com"}`,
	})

	// Update with partial data - should merge
	updated, err := svc.UpdateSecretFromRequest(context.Background(), user.ID, original.GetID(), model.SecretRequest{
		Type: model.TypeLogin,
		Data: `{"login":"user2"}`,
	})
	if err != nil {
		t.Fatalf("UpdateSecretFromRequest() error = %v", err)
	}

	if updated.GetMetadata() != "" {
		t.Errorf("Metadata should be empty, got %s", updated.GetMetadata())
	}
}

func TestSyncServicePostChangesEmpty(t *testing.T) {
	storage := NewMockStorage()
	syncSvc := NewSyncService(storage)

	user, _ := storage.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	result, err := syncSvc.PostChanges(context.Background(), user.ID, model.SyncRequest{})
	if err != nil {
		t.Fatalf("PostChanges() error = %v", err)
	}

	if result.Synced != 0 {
		t.Errorf("PostChanges().Synced = %d", result.Synced)
	}
}

func TestCreateSecretFromRequestNote(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	secret, err := svc.CreateSecretFromRequest(context.Background(), user.ID, model.SecretRequest{
		Type:     model.TypeNote,
		Metadata: "note",
		Data:     "This is my secret note content",
	})
	if err != nil {
		t.Fatalf("CreateSecretFromRequest() error = %v", err)
	}

	if secret.SecretType() != model.TypeNote {
		t.Errorf("SecretType = %s", secret.SecretType())
	}
}

func TestCreateSecretFromRequestDefault(t *testing.T) {
	storage := NewMockStorage()
	svc := New(storage, nil)

	user, _ := svc.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	secret, err := svc.CreateSecretFromRequest(context.Background(), user.ID, model.SecretRequest{
		Metadata: "unknown type",
		Data:     "some data",
	})
	if err != nil {
		t.Fatalf("CreateSecretFromRequest() error = %v", err)
	}

	// Default is TypeNote
	if secret.SecretType() != model.TypeNote {
		t.Errorf("SecretType = %s", secret.SecretType())
	}
}

func TestMockStorageMethods(t *testing.T) {
	storage := NewMockStorage()

	// Test Close
	if err := storage.Close(); err != nil {
		t.Errorf("Close() error = %v", err)
	}

	// Test Ping
	if err := storage.Ping(context.Background()); err != nil {
		t.Errorf("Ping() error = %v", err)
	}
}

func TestBatchGetSecrets(t *testing.T) {
	storage := NewMockStorage()
	user, _ := storage.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))

	// Create secrets
	s1 := &model.NoteSecret{BaseSecret: model.BaseSecret{ID: uuid.New(), UserID: user.ID}}
	storage.CreateSecret(context.Background(), user.ID, s1)
	s2 := &model.NoteSecret{BaseSecret: model.BaseSecret{ID: uuid.New(), UserID: user.ID}}
	storage.CreateSecret(context.Background(), user.ID, s2)

	results, err := storage.BatchGetSecrets(context.Background(), user.ID, []uuid.UUID{s1.GetID(), s2.GetID()})
	if err != nil {
		t.Fatalf("BatchGetSecrets() error = %v", err)
	}

	if len(results) != 2 {
		t.Errorf("BatchGetSecrets() count = %d", len(results))
	}
}
