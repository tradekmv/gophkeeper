// Package repository provides data access layer for GophKeeper.
package repository

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/tradekmv/gophkeeper.git/internal/crypto"
	"github.com/tradekmv/gophkeeper.git/internal/model"
)

// Storage defines the interface for data persistence.
type Storage interface {
	CreateUser(ctx context.Context, login string, passwordHash, salt []byte) (*model.User, error)
	GetUserByLogin(ctx context.Context, login string) (*model.User, error)
	CreateSecret(ctx context.Context, userID uuid.UUID, secret model.Secret) (model.Secret, error)
	GetSecret(ctx context.Context, userID, secretID uuid.UUID) (model.Secret, error)
	ListSecrets(ctx context.Context, userID uuid.UUID) ([]model.Secret, error)
	UpdateSecret(ctx context.Context, userID, secretID uuid.UUID, secret model.Secret) (model.Secret, error)
	DeleteSecret(ctx context.Context, userID, secretID uuid.UUID) error
	// UpsertSecret creates or updates a secret by client_id for sync
	UpsertSecret(ctx context.Context, userID uuid.UUID, secret model.Secret) (model.Secret, bool, error)
	// GetChangesSince returns secrets modified after 'since' timestamp (excluding soft-deleted)
	GetChangesSince(ctx context.Context, userID uuid.UUID, since time.Time) ([]model.Secret, error)
	GetDeletedSince(ctx context.Context, userID uuid.UUID, since time.Time) ([]string, error)
	Close() error
	Ping(ctx context.Context) error
}

func decodeSecret(id, userID uuid.UUID, clientID string, secretType string, metadata sql.NullString, encryptedValue []byte, createdAt, updatedAt time.Time, dec *crypto.Encrypter) (model.Secret, error) {
	data := encryptedValue

	// Try to decrypt if encrypter provided and data looks encrypted
	if dec != nil && len(encryptedValue) > 12 {
		decrypted, err := dec.Decrypt(encryptedValue)
		if err == nil {
			data = decrypted
		}
	}

	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}

	meta := ""
	if metadata.Valid {
		meta = metadata.String
	}

	switch model.SecretType(secretType) {
	case model.TypeLogin:
		secret := &model.LoginSecret{BaseSecret: model.BaseSecret{
			ID: id, UserID: userID, ClientID: clientID, Metadata: meta, CreatedAt: createdAt, UpdatedAt: updatedAt,
		}}
		if v, ok := m["login"].(string); ok {
			secret.Login = v
		}
		if v, ok := m["password"].(string); ok {
			secret.Password = v
		}
		if v, ok := m["url"].(string); ok {
			secret.URL = v
		}
		return secret, nil

	case model.TypeNote:
		secret := &model.NoteSecret{BaseSecret: model.BaseSecret{
			ID: id, UserID: userID, ClientID: clientID, Metadata: meta, CreatedAt: createdAt, UpdatedAt: updatedAt,
		}}
		if v, ok := m["content"].(string); ok {
			secret.Content = v
		}
		return secret, nil

	case model.TypeCard:
		secret := &model.CardSecret{BaseSecret: model.BaseSecret{
			ID: id, UserID: userID, ClientID: clientID, Metadata: meta, CreatedAt: createdAt, UpdatedAt: updatedAt,
		}}
		if v, ok := m["number"].(string); ok {
			secret.Number = v
		}
		if v, ok := m["holder_name"].(string); ok {
			secret.HolderName = v
		}
		if v, ok := m["expiry_mm"].(string); ok {
			secret.ExpiryMM = v
		}
		if v, ok := m["expiry_yy"].(string); ok {
			secret.ExpiryYY = v
		}
		if v, ok := m["cvv"].(string); ok {
			secret.CVV = v
		}
		return secret, nil

	case model.TypeOTP:
		secret := &model.OTPSecret{BaseSecret: model.BaseSecret{
			ID: id, UserID: userID, ClientID: clientID, Metadata: meta, CreatedAt: createdAt, UpdatedAt: updatedAt,
		}}
		if v, ok := m["secret"].(string); ok {
			secret.Secret = v
		}
		if v, ok := m["type"].(string); ok {
			secret.Type = v
		}
		if v, ok := m["issuer"].(string); ok {
			secret.Issuer = v
		}
		if v, ok := m["account"].(string); ok {
			secret.Account = v
		}
		if v, ok := m["digits"].(float64); ok {
			secret.Digits = int(v)
		}
		if v, ok := m["period"].(float64); ok {
			secret.Period = int(v)
		}
		if v, ok := m["counter"].(float64); ok {
			secret.Counter = int64(v)
		}
		return secret, nil

	case model.TypeFile:
		secret := &model.FileSecret{BaseSecret: model.BaseSecret{
			ID: id, UserID: userID, ClientID: clientID, Metadata: meta, CreatedAt: createdAt, UpdatedAt: updatedAt,
		}}
		if v, ok := m["filename"].(string); ok {
			secret.Filename = v
		}
		if v, ok := m["mime"].(string); ok {
			secret.MIME = v
		}
		if v, ok := m["size"].(float64); ok {
			secret.Size = int64(v)
		}
		if v, ok := m["content"].(string); ok {
			if decoded, err := base64.StdEncoding.DecodeString(v); err == nil {
				secret.Content = decoded
			}
		}
		return secret, nil

	default:
		return nil, fmt.Errorf("unknown secret type: %s", secretType)
	}
}
