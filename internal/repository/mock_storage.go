// Package repository provides mock implementations for testing.
package repository

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/tradekmv/gophkeeper.git/internal/model"
)

// MockSecret implements model.Secret for testing.
type MockSecret struct {
	id         uuid.UUID
	userID     uuid.UUID
	clientID   string
	secretType model.SecretType
	metadata   string
	data       string
	createdAt  time.Time
	updatedAt  time.Time
}

func (m *MockSecret) GetID() uuid.UUID             { return m.id }
func (m *MockSecret) GetUserID() uuid.UUID         { return m.userID }
func (m *MockSecret) GetClientID() string          { return m.clientID }
func (m *MockSecret) SecretType() model.SecretType { return m.secretType }
func (m *MockSecret) GetMetadata() string          { return m.metadata }
func (m *MockSecret) GetCreatedAt() time.Time      { return m.createdAt }
func (m *MockSecret) GetUpdatedAt() time.Time      { return m.updatedAt }

func (m *MockSecret) SetID(id uuid.UUID)       { m.id = id }
func (m *MockSecret) SetUserID(id uuid.UUID)   { m.userID = id }
func (m *MockSecret) SetClientID(id string)    { m.clientID = id }
func (m *MockSecret) SetCreatedAt(t time.Time) { m.createdAt = t }
func (m *MockSecret) SetUpdatedAt(t time.Time) { m.updatedAt = t }
func (m *MockSecret) SetMetadata(s string)     { m.metadata = s }

// MockStorage implements Storage interface for testing.
type MockStorage struct {
	mu      sync.RWMutex
	users   map[string]*model.User
	secrets map[uuid.UUID][]model.Secret
}

// NewMockStorage creates a new mock storage.
func NewMockStorage() *MockStorage {
	return &MockStorage{
		users:   make(map[string]*model.User),
		secrets: make(map[uuid.UUID][]model.Secret),
	}
}

func (m *MockStorage) CreateUser(ctx context.Context, login string, passwordHash, salt []byte) (*model.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	user := &model.User{
		ID:           uuid.New(),
		Login:        login,
		PasswordHash: passwordHash,
		PasswordSalt: salt,
		CreatedAt:    time.Now(),
	}
	m.users[login] = user
	return user, nil
}

func (m *MockStorage) GetUserByLogin(ctx context.Context, login string) (*model.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if user, ok := m.users[login]; ok {
		return user, nil
	}
	return nil, model.ErrUserNotFound
}

func (m *MockStorage) CreateSecret(ctx context.Context, userID uuid.UUID, secret model.Secret) (model.Secret, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	data, _ := model.MarshalSecretData(secret)
	s := &MockSecret{
		id:         uuid.New(),
		userID:     userID,
		secretType: secret.SecretType(),
		metadata:   secret.GetMetadata(),
		data:       data,
		createdAt:  time.Now(),
		updatedAt:  time.Now(),
	}

	secrets := m.secrets[userID]
	secrets = append(secrets, s)
	m.secrets[userID] = secrets

	return s, nil
}

func (m *MockStorage) GetSecret(ctx context.Context, userID, secretID uuid.UUID) (model.Secret, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	secrets, ok := m.secrets[userID]
	if !ok {
		return nil, model.ErrSecretNotFound
	}

	for _, s := range secrets {
		if s.GetID() == secretID {
			return s, nil
		}
	}
	return nil, model.ErrSecretNotFound
}

func (m *MockStorage) ListSecrets(ctx context.Context, userID uuid.UUID) ([]model.Secret, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.secrets[userID], nil
}

func (m *MockStorage) UpdateSecret(ctx context.Context, userID, secretID uuid.UUID, secret model.Secret) (model.Secret, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	secrets := m.secrets[userID]
	for i, s := range secrets {
		if s.GetID() == secretID {
			ms := s.(*MockSecret)
			ms.secretType = secret.SecretType()
			ms.metadata = secret.GetMetadata()
			data, _ := model.MarshalSecretData(secret)
			ms.data = data
			ms.updatedAt = time.Now()
			secrets[i] = ms
			m.secrets[userID] = secrets
			return ms, nil
		}
	}
	return nil, model.ErrSecretNotFound
}

func (m *MockStorage) DeleteSecret(ctx context.Context, userID, secretID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	secrets := m.secrets[userID]
	for i, s := range secrets {
		if s.GetID() == secretID {
			secrets = append(secrets[:i], secrets[i+1:]...)
			m.secrets[userID] = secrets
			return nil
		}
	}
	return nil
}

func (m *MockStorage) UpsertSecret(ctx context.Context, userID uuid.UUID, secret model.Secret) (model.Secret, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	clientID := secret.GetClientID()

	// Check if secret with this client_id exists
	for i, s := range m.secrets[userID] {
		if s.GetClientID() == clientID && clientID != "" {
			// Update existing
			m.secrets[userID][i] = secret
			return secret, false, nil
		}
	}

	// Create new
	m.secrets[userID] = append(m.secrets[userID], secret)
	return secret, true, nil
}

func (m *MockStorage) GetDeletedSince(ctx context.Context, userID uuid.UUID, since time.Time) ([]string, error) {
	return nil, nil
}

func (m *MockStorage) GetChangesSince(ctx context.Context, userID uuid.UUID, since time.Time) ([]model.Secret, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	secrets := m.secrets[userID]
	var result []model.Secret
	for _, s := range secrets {
		if s.GetUpdatedAt().After(since) {
			result = append(result, s)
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

// Reset clears all data.
func (m *MockStorage) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.users = make(map[string]*model.User)
	m.secrets = make(map[uuid.UUID][]model.Secret)
}

// AddSecret adds a secret directly to the mock (for test setup).
func (m *MockStorage) AddSecret(userID uuid.UUID, secret model.Secret) {
	m.mu.Lock()
	defer m.mu.Unlock()

	data, _ := model.MarshalSecretData(secret)
	s := &MockSecret{
		id:         secret.GetID(),
		userID:     userID,
		clientID:   secret.GetClientID(),
		secretType: secret.SecretType(),
		metadata:   secret.GetMetadata(),
		data:       data,
		createdAt:  time.Now(),
		updatedAt:  time.Now(),
	}

	secrets := m.secrets[userID]
	secrets = append(secrets, s)
	m.secrets[userID] = secrets
}
