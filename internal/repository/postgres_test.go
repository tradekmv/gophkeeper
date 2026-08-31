// Package repository provides tests for PostgresStorage using sqlmock.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/tradekmv/gophkeeper.git/internal/crypto"
	"github.com/tradekmv/gophkeeper.git/internal/model"
)

// mockTxRunner implements TxRunner for testing
type mockTxRunner struct {
	tx   *sql.Tx
	err  error
	once bool
}

func (m *mockTxRunner) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	if m.once {
		m.once = false
		return m.tx, m.err
	}
	return nil, errors.New("unexpected BeginTx call")
}

func newMockPostgres(t *testing.T) (*PostgresStorage, sqlmock.Sqlmock, func()) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}

	enc, _ := crypto.NewEncrypter([]byte("0123456789abcdef0123456789abcdef"))
	storage := &PostgresStorage{db: db, encrypter: enc}

	return storage, mock, func() {
		db.Close()
	}
}

// newMockPostgresNoEncrypt creates storage without encryption for testing
func newMockPostgresNoEncrypt(t *testing.T) (*PostgresStorage, sqlmock.Sqlmock, func()) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}

	storage := &PostgresStorage{db: db, encrypter: nil}

	return storage, mock, func() {
		db.Close()
	}
}

func TestPostgresStorageClose(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	mock.ExpectClose()
	err := storage.Close()
	if err != nil {
		t.Errorf("Close() error = %v", err)
	}
}

func TestPostgresStoragePing(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	mock.ExpectPing()
	err := storage.Ping(context.Background())
	if err != nil {
		t.Errorf("Ping() error = %v", err)
	}
}

func TestPostgresStorageCreateUser(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	createdAt := time.Now()

	mock.ExpectQuery("INSERT INTO users").
		WithArgs("testuser", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "login", "password_hash", "password_salt", "created_at"}).
			AddRow(userID, "testuser", []byte("hash"), []byte("salt"), createdAt))

	user, err := storage.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	if user.Login != "testuser" {
		t.Errorf("Login = %s, want testuser", user.Login)
	}
}

func TestPostgresStorageCreateUserUniqueViolation(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	mock.ExpectQuery("INSERT INTO users").
		WithArgs("testuser", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnError(&pq.Error{Code: "23505"})

	_, err := storage.CreateUser(context.Background(), "testuser", []byte("hash"), []byte("salt"))
	if err == nil {
		t.Fatal("CreateUser should return error for unique violation")
	}
}

func TestPostgresStorageGetUserByLogin(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	createdAt := time.Now()

	mock.ExpectQuery("SELECT id, login, password_hash, password_salt, created_at FROM users WHERE login").
		WithArgs("testuser").
		WillReturnRows(sqlmock.NewRows([]string{"id", "login", "password_hash", "password_salt", "created_at"}).
			AddRow(userID, "testuser", []byte("hash"), []byte("salt"), createdAt))

	user, err := storage.GetUserByLogin(context.Background(), "testuser")
	if err != nil {
		t.Fatalf("GetUserByLogin() error = %v", err)
	}
	if user.Login != "testuser" {
		t.Errorf("Login = %s, want testuser", user.Login)
	}
}

func TestPostgresStorageGetUserByLoginNotFound(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	mock.ExpectQuery("SELECT id, login, password_hash, password_salt, created_at FROM users WHERE login").
		WithArgs("nonexistent").
		WillReturnError(sql.ErrNoRows)

	user, err := storage.GetUserByLogin(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("GetUserByLogin() should return error for nonexistent login")
	}
	if user != nil {
		t.Error("User should be nil")
	}
}

func TestPostgresStorageCreateSecret(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	secretID := uuid.New()
	createdAt := time.Now()
	updatedAt := createdAt.Add(time.Second)

	// INSERT with RETURNING all columns
	mock.ExpectQuery("INSERT INTO secrets").
		WithArgs(userID, sqlmock.AnyArg(), "login", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "secret_type", "client_id", "metadata", "data", "created_at", "updated_at", "version"}).
			AddRow(secretID, userID, "login", "cli1", "test-meta", []byte(`{"login":"user","password":"pass"}`), createdAt, updatedAt, 1))

	secret := &model.LoginSecret{
		BaseSecret: model.BaseSecret{Metadata: "test-meta"},
		Login:      "user",
		Password:   "pass",
	}

	created, err := storage.CreateSecret(context.Background(), userID, secret)
	if err != nil {
		t.Fatalf("CreateSecret() error = %v", err)
	}
	if created.GetID() != secretID {
		t.Errorf("Created ID = %v, want %v", created.GetID(), secretID)
	}
}

func TestPostgresStorageGetSecret(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	secretID := uuid.New()
	createdAt := time.Now()
	updatedAt := createdAt.Add(time.Second)

	mock.ExpectQuery(`SELECT.*client_id.*FROM secrets WHERE`).
		WithArgs(secretID, userID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "client_id", "secret_type", "metadata", "data", "created_at", "updated_at", "version"}).
			AddRow(secretID, userID, "cli1", "login", "test", []byte(`{"login":"user","password":"pass"}`), createdAt, updatedAt, 1))

	secret, err := storage.GetSecret(context.Background(), userID, secretID)
	if err != nil {
		t.Fatalf("GetSecret() error = %v", err)
	}
	if secret == nil {
		t.Fatal("Secret should not be nil")
	}
}

func TestPostgresStorageGetSecretNotFound(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	secretID := uuid.New()

	mock.ExpectQuery(`SELECT.*client_id.*FROM secrets WHERE`).
		WithArgs(secretID, userID).
		WillReturnError(sql.ErrNoRows)

	secret, err := storage.GetSecret(context.Background(), userID, secretID)
	if err == nil {
		t.Fatal("GetSecret() should return error for nonexistent ID")
	}
	if secret != nil {
		t.Error("Secret should be nil")
	}
}

func TestPostgresStorageListSecrets(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	createdAt := time.Now()
	updatedAt := createdAt.Add(time.Second)

	mock.ExpectQuery(`SELECT.*client_id.*FROM secrets WHERE`).
		WithArgs(userID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "client_id", "secret_type", "metadata", "data", "created_at", "updated_at", "version"}).
			AddRow(uuid.New(), userID, "c1", "login", "login1", []byte(`{"login":"u1"}`), createdAt, updatedAt, 1).
			AddRow(uuid.New(), userID, "c2", "note", "note1", []byte(`{"content":"n1"}`), createdAt, updatedAt, 1))

	secrets, err := storage.ListSecrets(context.Background(), userID)
	if err != nil {
		t.Fatalf("ListSecrets() error = %v", err)
	}
	if len(secrets) != 2 {
		t.Errorf("ListSecrets() = %d, want 2", len(secrets))
	}
}

func TestPostgresStorageListSecretsEmpty(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()

	mock.ExpectQuery(`SELECT.*client_id.*FROM secrets WHERE`).
		WithArgs(userID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "client_id", "secret_type", "metadata", "data", "created_at", "updated_at", "version"}))

	secrets, err := storage.ListSecrets(context.Background(), userID)
	if err != nil {
		t.Fatalf("ListSecrets() error = %v", err)
	}
	if len(secrets) != 0 {
		t.Errorf("ListSecrets() = %d, want 0", len(secrets))
	}
}

func TestPostgresStorageUpdateSecret(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	secretID := uuid.New()
	createdAt := time.Now()
	updatedAt := createdAt.Add(time.Second)

	// Update
	mock.ExpectExec("UPDATE secrets SET metadata").
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), secretID, userID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	// GetSecret inside UpdateSecret
	mock.ExpectQuery(`SELECT.*client_id.*FROM secrets WHERE`).
		WithArgs(secretID, userID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "client_id", "secret_type", "metadata", "data", "created_at", "updated_at", "version"}).
			AddRow(secretID, userID, "cli1", "login", "updated", []byte(`{"login":"u","password":"p"}`), createdAt, updatedAt, 2))

	secret := &model.LoginSecret{
		BaseSecret: model.BaseSecret{Metadata: "updated"},
		Login:      "u",
		Password:   "p",
	}

	updated, err := storage.UpdateSecret(context.Background(), userID, secretID, secret)
	if err != nil {
		t.Fatalf("UpdateSecret() error = %v", err)
	}
	if updated.GetMetadata() != "updated" {
		t.Errorf("Metadata = %s, want updated", updated.GetMetadata())
	}
}

func TestPostgresStorageUpdateSecretNotFound(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	secretID := uuid.New()

	mock.ExpectExec("UPDATE secrets SET metadata").
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), secretID, userID).
		WillReturnResult(sqlmock.NewResult(0, 0))

	secret := &model.LoginSecret{
		BaseSecret: model.BaseSecret{Metadata: "updated"},
		Login:      "u",
		Password:   "p",
	}

	updated, err := storage.UpdateSecret(context.Background(), userID, secretID, secret)
	if err == nil {
		t.Fatal("UpdateSecret() should return error for nonexistent ID")
	}
	if updated != nil {
		t.Error("Updated secret should be nil")
	}
}

func TestPostgresStorageDeleteSecret(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	secretID := uuid.New()

	mock.ExpectExec("UPDATE secrets SET deleted_at").
		WithArgs(secretID, userID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := storage.DeleteSecret(context.Background(), userID, secretID)
	if err != nil {
		t.Fatalf("DeleteSecret() error = %v", err)
	}
}

func TestPostgresStorageGetChangesSince(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	since := time.Now().Add(-time.Hour)
	createdAt := time.Now()
	updatedAt := createdAt.Add(time.Second)

	mock.ExpectQuery("SELECT id, user_id, COALESCE").
		WithArgs(userID, since).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "client_id", "secret_type", "metadata", "data", "created_at", "updated_at", "version"}).
			AddRow(uuid.New(), userID, "", "login", "changed", []byte(`{"login":"u"}`), createdAt, updatedAt, 2))

	changes, err := storage.GetChangesSince(context.Background(), userID, since)
	if err != nil {
		t.Fatalf("GetChangesSince() error = %v", err)
	}
	if len(changes) != 1 {
		t.Errorf("GetChangesSince() = %d, want 1", len(changes))
	}
}

func TestPostgresStorageGetDeletedSince(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	since := time.Now().Add(-time.Hour)

	mock.ExpectQuery("SELECT id::text FROM secrets WHERE user_id").
		WithArgs(userID, since).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).
			AddRow(uuid.New().String()).
			AddRow(uuid.New().String()))

	deleted, err := storage.GetDeletedSince(context.Background(), userID, since)
	if err != nil {
		t.Fatalf("GetDeletedSince() error = %v", err)
	}
	if len(deleted) != 2 {
		t.Errorf("GetDeletedSince() = %d, want 2", len(deleted))
	}
}

// Test without encryption
func TestPostgresStorageWithoutEncryption(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	storage := &PostgresStorage{db: db, encrypter: nil}

	userID := uuid.New()
	secretID := uuid.New()
	createdAt := time.Now()
	updatedAt := createdAt.Add(time.Second)

	mock.ExpectQuery(`SELECT.*client_id.*FROM secrets WHERE`).
		WithArgs(secretID, userID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "client_id", "secret_type", "metadata", "data", "created_at", "updated_at", "version"}).
			AddRow(secretID, userID, "cli1", "login", "test", []byte(`{"login":"u"}`), createdAt, updatedAt, 1))

	_, err = storage.GetSecret(context.Background(), userID, secretID)
	if err != nil {
		t.Fatalf("GetSecret() error = %v", err)
	}
}

func TestPostgresStorageUpsertSecretBeginError(t *testing.T) {
	storage, _, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	secret := &model.LoginSecret{
		BaseSecret: model.BaseSecret{
			ID:     uuid.New(),
			UserID: userID,
		},
		Login:    "test",
		Password: "pass",
	}

	runner := &mockTxRunner{err: errors.New("begin failed")}
	_, _, err := storage.UpsertSecretWithTx(context.Background(), userID, secret, runner)
	if err == nil {
		t.Fatal("UpsertSecret should return error on begin failure")
	}
}

func TestPostgresStorageFindByClientID(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	secretID := uuid.New()
	createdAt := time.Now()

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, user_id, COALESCE").
		WithArgs(userID, "client-123").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "client_id", "secret_type", "metadata", "data", "created_at", "updated_at", "version"}).
			AddRow(secretID, userID, "client-123", "login", "meta", []byte(`{}`), createdAt, createdAt, 1))
	mock.ExpectRollback()

	secret, err := storage.FindByClientID(context.Background(), userID, "client-123")
	if err != nil {
		t.Fatalf("FindByClientID error: %v", err)
	}
	if secret == nil {
		t.Fatal("Secret should not be nil")
	}
}

func TestPostgresStorageFindByClientIDNotFound(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, user_id, COALESCE").
		WithArgs(userID, "nonexistent").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	_, err := storage.FindByClientID(context.Background(), userID, "nonexistent")
	if err != model.ErrSecretNotFound {
		t.Errorf("Expected ErrSecretNotFound, got: %v", err)
	}
}

func TestPostgresStorageCreateByClientID(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	secretID := uuid.New()
	createdAt := time.Now()

	secret := &model.LoginSecret{
		BaseSecret: model.BaseSecret{
			ID:       secretID,
			UserID:   userID,
			ClientID: "client-new",
		},
		Login:    "test",
		Password: "pass",
	}

	mock.ExpectBegin()
	mock.ExpectQuery("INSERT INTO secrets").
		WithArgs(userID, "client-new", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(secretID))
	mock.ExpectQuery(`SELECT id, user_id, COALESCE.*FROM secrets WHERE`).
		WithArgs(secretID, userID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "client_id", "secret_type", "metadata", "data", "created_at", "updated_at", "version"}).
			AddRow(secretID, userID, "client-new", "login", "meta", []byte(`{}`), createdAt, createdAt, 1))
	mock.ExpectCommit()

	created, isNew, err := storage.CreateByClientID(context.Background(), userID, "client-new", secret)
	if err != nil {
		t.Fatalf("CreateByClientID error: %v", err)
	}
	if !isNew {
		t.Error("Should be isNew=true")
	}
	if created == nil {
		t.Fatal("Created secret should not be nil")
	}
}

func TestPostgresStorageCreateByClientIDBeginError(t *testing.T) {
	storage, _, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	secret := &model.LoginSecret{
		BaseSecret: model.BaseSecret{
			ID:     uuid.New(),
			UserID: userID,
		},
		Login:    "test",
		Password: "pass",
	}

	_, _, err := storage.CreateByClientID(context.Background(), userID, "client-123", secret)
	if err == nil {
		t.Fatal("CreateByClientID should return error on begin failure")
	}
}

func TestPostgresStorageCreateByClientIDCommitError(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	secretID := uuid.New()

	secret := &model.LoginSecret{
		BaseSecret: model.BaseSecret{
			ID:       secretID,
			UserID:   userID,
			ClientID: "client-123",
		},
		Login:    "test",
		Password: "pass",
	}

	mock.ExpectBegin()
	mock.ExpectQuery("INSERT INTO secrets").
		WithArgs(userID, "client-123", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(secretID))
	mock.ExpectQuery(`SELECT id, user_id, COALESCE.*FROM secrets WHERE`).
		WithArgs(secretID, userID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "client_id", "secret_type", "metadata", "data", "created_at", "updated_at", "version"}).
			AddRow(secretID, userID, "client-123", "login", "meta", []byte(`{}`), time.Now(), time.Now(), 1))
	mock.ExpectCommit().WillReturnError(errors.New("commit failed"))

	_, _, err := storage.CreateByClientID(context.Background(), userID, "client-123", secret)
	if err == nil {
		t.Fatal("CreateByClientID should return error on commit failure")
	}
}

func TestPostgresStorageUpdateByClientIDBeginError(t *testing.T) {
	storage, _, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	secret := &model.LoginSecret{
		BaseSecret: model.BaseSecret{
			ID:     uuid.New(),
			UserID: userID,
		},
		Login:    "test",
		Password: "pass",
	}

	_, _, err := storage.UpdateByClientID(context.Background(), userID, "client-123", secret)
	if err == nil {
		t.Fatal("UpdateByClientID should return error on begin failure")
	}
}

func TestPostgresStorageUpsertSecretCreateNew(t *testing.T) {
	storage, mock, cleanup := newMockPostgres(t)
	defer cleanup()

	userID := uuid.New()
	secretID := uuid.New()
	createdAt := time.Now()

	// Empty clientID -> create new
	secret := &model.LoginSecret{
		BaseSecret: model.BaseSecret{
			ID:     secretID,
			UserID: userID,
			// No ClientID - empty string
		},
		Login:    "test",
		Password: "pass",
	}

	mock.ExpectBegin()
	mock.ExpectQuery("INSERT INTO secrets").
		WithArgs(userID, "", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(secretID))
	mock.ExpectQuery(`SELECT id, user_id, COALESCE.*FROM secrets WHERE`).
		WithArgs(secretID, userID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "client_id", "secret_type", "metadata", "data", "created_at", "updated_at", "version"}).
			AddRow(secretID, userID, "", "login", "meta", []byte(`{}`), createdAt, createdAt, 1))
	mock.ExpectCommit()

	_, isNew, err := storage.UpsertSecret(context.Background(), userID, secret)
	if err != nil {
		t.Fatalf("UpsertSecret error: %v", err)
	}
	if !isNew {
		t.Error("Should be isNew=true for new secret")
	}
}

func TestPostgresStorageUpdateByClientIDSuccess(t *testing.T) {
	storage, mock, cleanup := newMockPostgresNoEncrypt(t)
	defer cleanup()

	userID := uuid.New()
	secretID := uuid.New()
	createdAt := time.Now()

	// Create a valid JSON secret data (no encryption)
	secretData := []byte(`{"login":"testuser","password":"testpass","url":""}`)

	// UpdateByClientID
	mock.ExpectBegin()
	mock.ExpectQuery("UPDATE secrets SET").
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "client_id", "secret_type", "metadata", "data", "created_at", "updated_at", "version"}).
			AddRow(secretID, userID, "cli-upd", "login", "meta", secretData, createdAt, createdAt, 2))
	mock.ExpectCommit()

	secret := &model.LoginSecret{
		BaseSecret: model.BaseSecret{
			ID:       secretID,
			UserID:   userID,
			ClientID: "cli-upd",
		},
		Login:    "updated",
		Password: "newpass",
	}

	updated, isNew, err := storage.UpdateByClientID(context.Background(), userID, "cli-upd", secret)
	if err != nil {
		t.Fatalf("UpdateByClientID error: %v", err)
	}
	if isNew {
		t.Error("Should be isNew=false for update")
	}
	if updated == nil {
		t.Fatal("Updated secret should not be nil")
	}
}

func TestPostgresStorageUpdateByClientIDCommitError(t *testing.T) {
	storage, mock, cleanup := newMockPostgresNoEncrypt(t)
	defer cleanup()

	userID := uuid.New()
	secretID := uuid.New()

	secretData := []byte(`{"login":"test","password":"pass"}`)

	mock.ExpectBegin()
	mock.ExpectQuery("UPDATE secrets SET").
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "client_id", "secret_type", "metadata", "data", "created_at", "updated_at", "version"}).
			AddRow(secretID, userID, "cli-err", "login", "meta", secretData, time.Now(), time.Now(), 2))
	mock.ExpectCommit().WillReturnError(errors.New("commit failed"))

	secret := &model.LoginSecret{
		BaseSecret: model.BaseSecret{
			ID:       secretID,
			UserID:   userID,
			ClientID: "cli-err",
		},
		Login:    "test",
		Password: "pass",
	}

	_, _, err := storage.UpdateByClientID(context.Background(), userID, "cli-err", secret)
	if err == nil {
		t.Fatal("UpdateByClientID should return error on commit failure")
	}
}
