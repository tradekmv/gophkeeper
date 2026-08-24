// Package repository provides PostgreSQL implementation of Storage.
package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/tradekmv/gophkeeper.git/internal/crypto"
	"github.com/tradekmv/gophkeeper.git/internal/model"
)

// TxRunner interface for transaction operations (allows mocking in tests)
type TxRunner interface {
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
}

// sqlDBRunner wraps *sql.DB to implement TxRunner
type sqlDBRunner struct {
	db *sql.DB
}

// BeginTx implements TxRunner interface
func (r *sqlDBRunner) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return r.db.BeginTx(ctx, opts)
}

// PostgresStorage implements Storage with PostgreSQL.
type PostgresStorage struct {
	db        *sql.DB
	encrypter *crypto.Encrypter
}

// NewPostgresStorage creates a new PostgreSQL storage.
func NewPostgresStorage(ctx context.Context, dsn string, encryptionKey []byte) (*PostgresStorage, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}

	var encrypter *crypto.Encrypter
	if len(encryptionKey) >= 32 {
		enc, err := crypto.NewEncrypter(encryptionKey[:32])
		if err != nil {
			return nil, fmt.Errorf("create encrypter: %w", err)
		}
		encrypter = enc
	}

	return &PostgresStorage{db: db, encrypter: encrypter}, nil
}

// Close closes the database connection.
func (s *PostgresStorage) Close() error {
	return s.db.Close()
}

// Ping checks the database connection.
func (s *PostgresStorage) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

// CreateUser creates a new user in the database.
func (s *PostgresStorage) CreateUser(ctx context.Context, login string, passwordHash, salt []byte) (*model.User, error) {
	var user model.User
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO users (login, password_hash, password_salt) VALUES ($1, $2, $3) 
		 RETURNING id, login, password_hash, password_salt, created_at`,
		login, passwordHash, salt,
	).Scan(&user.ID, &user.Login, &user.PasswordHash, &user.PasswordSalt, &user.CreatedAt)
	if err != nil {
		// Map pq unique violation to model error
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" { // unique_violation
				return nil, model.ErrUserExists
			}
		}
		return nil, fmt.Errorf("create user: %w", err)
	}
	return &user, nil
}

// GetUserByLogin retrieves a user by login.
func (s *PostgresStorage) GetUserByLogin(ctx context.Context, login string) (*model.User, error) {
	var user model.User
	err := s.db.QueryRowContext(ctx,
		`SELECT id, login, password_hash, password_salt, created_at FROM users WHERE login = $1`,
		login,
	).Scan(&user.ID, &user.Login, &user.PasswordHash, &user.PasswordSalt, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, model.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by login: %w", err)
	}
	return &user, nil
}

// CreateSecret creates a new secret for a user.
func (s *PostgresStorage) CreateSecret(ctx context.Context, userID uuid.UUID, secret model.Secret) (model.Secret, error) {
	data, err := model.MarshalSecret(secret)
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}

	if s.encrypter != nil {
		data, err = s.encrypter.EncryptValue(data)
		if err != nil {
			return nil, fmt.Errorf("encrypt: %w", err)
		}
	}

	var id, uid uuid.UUID
	var clientID string
	var secretType string
	var metadata sql.NullString
	var createdAt, updatedAt time.Time
	var version int
	var decryptedData []byte
	err = s.db.QueryRowContext(ctx,
		`INSERT INTO secrets (user_id, client_id, secret_type, metadata, data) VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, user_id, secret_type, COALESCE(client_id, ''), metadata, data, created_at, updated_at, version`,
		userID, secret.GetClientID(), string(secret.SecretType()), secret.GetMetadata(), data,
	).Scan(&id, &uid, &secretType, &clientID, &metadata, &decryptedData, &createdAt, &updatedAt, &version)
	if err != nil {
		return nil, fmt.Errorf("create secret: %w", err)
	}

	return decodeSecret(id, uid, clientID, secretType, metadata, decryptedData, createdAt, updatedAt, s.encrypter)
}

// GetSecret retrieves a secret by ID.
func (s *PostgresStorage) GetSecret(ctx context.Context, userID, secretID uuid.UUID) (model.Secret, error) {
	var id, uid uuid.UUID
	var clientID string
	var secretType string
	var metadata sql.NullString
	var data []byte
	var createdAt, updatedAt time.Time
	var version int

	err := s.db.QueryRowContext(ctx,
		`SELECT id, user_id, COALESCE(client_id, ''), secret_type, metadata, data, created_at, updated_at, version
		 FROM secrets WHERE id = $1 AND user_id = $2`,
		secretID, userID,
	).Scan(&id, &uid, &clientID, &secretType, &metadata, &data, &createdAt, &updatedAt, &version)
	if err == sql.ErrNoRows {
		return nil, model.ErrSecretNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get secret: %w", err)
	}

	return decodeSecret(id, uid, clientID, secretType, metadata, data, createdAt, updatedAt, s.encrypter)
}

// ListSecrets retrieves all secrets for a user.
func (s *PostgresStorage) ListSecrets(ctx context.Context, userID uuid.UUID) ([]model.Secret, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, user_id, COALESCE(client_id, ''), secret_type, metadata, data, created_at, updated_at, version
		 FROM secrets WHERE user_id = $1 AND deleted_at IS NULL ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list secrets: %w", err)
	}
	defer rows.Close()

	var secrets []model.Secret
	for rows.Next() {
		var id, uid uuid.UUID
		var clientID string
		var secretType string
		var metadata sql.NullString
		var data []byte
		var createdAt, updatedAt time.Time
		var version int

		if err := rows.Scan(&id, &uid, &clientID, &secretType, &metadata, &data, &createdAt, &updatedAt, &version); err != nil {
			return nil, fmt.Errorf("scan secret: %w", err)
		}

		secret, err := decodeSecret(id, uid, clientID, secretType, metadata, data, createdAt, updatedAt, s.encrypter)
		if err != nil {
			return nil, err
		}
		secrets = append(secrets, secret)
	}

	return secrets, rows.Err()
}

// UpdateSecret updates an existing secret.
func (s *PostgresStorage) UpdateSecret(ctx context.Context, userID, secretID uuid.UUID, secret model.Secret) (model.Secret, error) {
	data, err := model.MarshalSecret(secret)
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}

	if s.encrypter != nil {
		data, err = s.encrypter.EncryptValue(data)
		if err != nil {
			return nil, fmt.Errorf("encrypt: %w", err)
		}
	}

	result, err := s.db.ExecContext(ctx,
		`UPDATE secrets SET metadata = $1, data = $2, updated_at = NOW(), version = version + 1
		 WHERE id = $3 AND user_id = $4 AND deleted_at IS NULL`,
		secret.GetMetadata(), data, secretID, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("update secret: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return nil, model.ErrSecretNotFound
	}

	return s.GetSecret(ctx, userID, secretID)
}

// DeleteSecret soft-deletes a secret.
func (s *PostgresStorage) DeleteSecret(ctx context.Context, userID, secretID uuid.UUID) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE secrets SET deleted_at = NOW() WHERE id = $1 AND user_id = $2`,
		secretID, userID,
	)
	return err
}

// GetChangesSince retrieves secrets updated since the given time.
func (s *PostgresStorage) GetChangesSince(ctx context.Context, userID uuid.UUID, since time.Time) ([]model.Secret, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, user_id, COALESCE(client_id, ''), secret_type, metadata, data, created_at, updated_at, version
		 FROM secrets WHERE user_id = $1 AND updated_at > $2 AND deleted_at IS NULL ORDER BY updated_at ASC`,
		userID, since,
	)
	if err != nil {
		return nil, fmt.Errorf("get changes: %w", err)
	}
	defer rows.Close()

	var secrets []model.Secret
	for rows.Next() {
		var id, uid uuid.UUID
		var clientID string
		var secretType string
		var metadata sql.NullString
		var data []byte
		var createdAt, updatedAt time.Time
		var version int

		if err := rows.Scan(&id, &uid, &clientID, &secretType, &metadata, &data, &createdAt, &updatedAt, &version); err != nil {
			return nil, fmt.Errorf("scan secret: %w", err)
		}

		secret, err := decodeSecret(id, uid, clientID, secretType, metadata, data, createdAt, updatedAt, s.encrypter)
		if err != nil {
			return nil, err
		}
		secrets = append(secrets, secret)
	}

	return secrets, rows.Err()
}

// GetDeletedSince retrieves IDs of secrets deleted since the given time.
func (s *PostgresStorage) GetDeletedSince(ctx context.Context, userID uuid.UUID, since time.Time) ([]string, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id::text FROM secrets WHERE user_id = $1 AND deleted_at > $2`,
		userID, since,
	)
	if err != nil {
		return nil, fmt.Errorf("get deleted: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan id: %w", err)
		}
		ids = append(ids, id)
	}

	return ids, rows.Err()
}

// UpsertSecret creates or updates a secret by client_id for sync idempotency.
func (s *PostgresStorage) UpsertSecret(ctx context.Context, userID uuid.UUID, secret model.Secret) (model.Secret, bool, error) {
	clientID := secret.GetClientID()

	// If client_id is provided, try to find existing secret
	if clientID != "" {
		existing, err := s.FindByClientID(ctx, userID, clientID)
		if err == nil && existing != nil {
			return s.UpdateByClientID(ctx, userID, clientID, secret)
		}
	}

	// Create new secret
	return s.CreateByClientID(ctx, userID, clientID, secret)
}

// FindByClientID finds a secret by client_id (exposed for testing).
func (s *PostgresStorage) FindByClientID(ctx context.Context, userID uuid.UUID, clientID string) (model.Secret, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	secret, err := s.findByClientIDTx(ctx, tx, userID, clientID)
	if err != nil {
		return nil, err
	}
	if secret == nil {
		return nil, model.ErrSecretNotFound
	}
	return secret, nil
}

// CreateByClientID creates a secret with specific client_id (exposed for testing).
func (s *PostgresStorage) CreateByClientID(ctx context.Context, userID uuid.UUID, clientID string, secret model.Secret) (model.Secret, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	created, err := s.createSecretTx(ctx, tx, userID, secret)
	if err != nil {
		return nil, false, err
	}

	if err := tx.Commit(); err != nil {
		return nil, false, fmt.Errorf("commit: %w", err)
	}
	return created, true, nil
}

// UpdateByClientID updates a secret by client_id (exposed for testing).
func (s *PostgresStorage) UpdateByClientID(ctx context.Context, userID uuid.UUID, clientID string, secret model.Secret) (model.Secret, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	updated, _, err := s.updateByClientIDTx(ctx, tx, userID, clientID, secret)
	if err != nil {
		return nil, false, err
	}

	if err := tx.Commit(); err != nil {
		return nil, false, fmt.Errorf("commit: %w", err)
	}
	return updated, false, nil
}

// UpsertSecretWithTx performs upsert with a transaction runner (for testing with mocks).
func (s *PostgresStorage) UpsertSecretWithTx(ctx context.Context, userID uuid.UUID, secret model.Secret, txRunner TxRunner) (model.Secret, bool, error) {
	tx, err := txRunner.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	clientID := secret.GetClientID()

	// If client_id is provided, try to find existing secret with lock
	if clientID != "" {
		existing, err := s.findByClientIDTx(ctx, tx, userID, clientID)
		if err != nil {
			return nil, false, err
		}
		if existing != nil {
			// Update existing secret
			updated, _, err := s.updateByClientIDTx(ctx, tx, userID, clientID, secret)
			if err != nil {
				return nil, false, err
			}
			if err := tx.Commit(); err != nil {
				return nil, false, fmt.Errorf("commit: %w", err)
			}
			return updated, false, nil
		}
	}

	// Create new secret
	created, err := s.createSecretTx(ctx, tx, userID, secret)
	if err != nil {
		return nil, false, err
	}

	if err := tx.Commit(); err != nil {
		return nil, false, fmt.Errorf("commit: %w", err)
	}
	return created, true, nil
}

// findByClientIDTx finds a secret by client_id with FOR UPDATE lock.
func (s *PostgresStorage) findByClientIDTx(ctx context.Context, tx *sql.Tx, userID uuid.UUID, clientID string) (model.Secret, error) {
	var id, uid uuid.UUID
	var scannedClientID string
	var secretType string
	var metadata sql.NullString
	var data []byte
	var createdAt, updatedAt time.Time
	var version int

	err := tx.QueryRowContext(ctx,
		`SELECT id, user_id, COALESCE(client_id, ''), secret_type, metadata, data, created_at, updated_at, version
		 FROM secrets WHERE user_id = $1 AND client_id = $2 AND deleted_at IS NULL FOR UPDATE`,
		userID, clientID,
	).Scan(&id, &uid, &scannedClientID, &secretType, &metadata, &data, &createdAt, &updatedAt, &version)

	if err == sql.ErrNoRows {
		return nil, nil // Not found - caller should create new
	}
	if err != nil {
		return nil, fmt.Errorf("find by client_id: %w", err)
	}

	return decodeSecret(id, uid, scannedClientID, secretType, metadata, data, createdAt, updatedAt, s.encrypter)
}

// updateByClientIDTx updates a secret by client_id within a transaction.
func (s *PostgresStorage) updateByClientIDTx(ctx context.Context, tx *sql.Tx, userID uuid.UUID, clientID string, secret model.Secret) (model.Secret, bool, error) {
	data, err := model.MarshalSecret(secret)
	if err != nil {
		return nil, false, fmt.Errorf("marshal: %w", err)
	}

	if s.encrypter != nil {
		data, err = s.encrypter.EncryptValue(data)
		if err != nil {
			return nil, false, fmt.Errorf("encrypt: %w", err)
		}
	}

	var id, uid uuid.UUID
	var secretType string
	var scannedClientID string
	var metadata sql.NullString
	var dataOut []byte
	var createdAt, updatedAt time.Time
	var version int

	err = tx.QueryRowContext(ctx,
		`UPDATE secrets SET metadata = $1, data = $2, updated_at = NOW(), version = version + 1
		 WHERE user_id = $3 AND client_id = $4 AND deleted_at IS NULL
		 RETURNING id, user_id, client_id, secret_type, metadata, data, created_at, updated_at, version`,
		secret.GetMetadata(), data, userID, clientID,
	).Scan(&id, &uid, &scannedClientID, &secretType, &metadata, &dataOut, &createdAt, &updatedAt, &version)

	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("update by client_id: %w", err)
	}

	updated, err := decodeSecret(id, uid, clientID, secretType, metadata, dataOut, createdAt, updatedAt, s.encrypter)
	return updated, false, err
}

// createSecretTx creates a secret within a transaction.
func (s *PostgresStorage) createSecretTx(ctx context.Context, tx *sql.Tx, userID uuid.UUID, secret model.Secret) (model.Secret, error) {
	data, err := model.MarshalSecret(secret)
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}

	if s.encrypter != nil {
		data, err = s.encrypter.EncryptValue(data)
		if err != nil {
			return nil, fmt.Errorf("encrypt: %w", err)
		}
	}

	var id uuid.UUID
	err = tx.QueryRowContext(ctx,
		`INSERT INTO secrets (user_id, client_id, secret_type, metadata, data) VALUES ($1, $2, $3, $4, $5)
		 RETURNING id`,
		userID, secret.GetClientID(), string(secret.SecretType()), secret.GetMetadata(), data,
	).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("create secret: %w", err)
	}

	return s.getSecretTx(ctx, tx, userID, id)
}

// getSecretTx retrieves a secret by ID within a transaction.
func (s *PostgresStorage) getSecretTx(ctx context.Context, tx *sql.Tx, userID, secretID uuid.UUID) (model.Secret, error) {
	var id, uid uuid.UUID
	var scannedClientID string
	var secretType string
	var metadata sql.NullString
	var data []byte
	var createdAt, updatedAt time.Time
	var version int

	err := tx.QueryRowContext(ctx,
		`SELECT id, user_id, COALESCE(client_id, ''), secret_type, metadata, data, created_at, updated_at, version
		 FROM secrets WHERE id = $1 AND user_id = $2`,
		secretID, userID,
	).Scan(&id, &uid, &scannedClientID, &secretType, &metadata, &data, &createdAt, &updatedAt, &version)
	if err == sql.ErrNoRows {
		return nil, model.ErrSecretNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get secret: %w", err)
	}

	return decodeSecret(id, uid, scannedClientID, secretType, metadata, data, createdAt, updatedAt, s.encrypter)
}
