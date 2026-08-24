// Package service provides business logic for GophKeeper.
package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/tradekmv/gophkeeper.git/internal/auth"
	"github.com/tradekmv/gophkeeper.git/internal/model"
	"github.com/tradekmv/gophkeeper.git/internal/repository"
)

// Service provides business logic operations.
type Service struct {
	repo    repository.Storage
	authSvc *auth.Service
}

// New creates a new Service.
func New(repo repository.Storage, authSvc *auth.Service) *Service {
	return &Service{repo: repo, authSvc: authSvc}
}

// CreateUser creates a new user.
func (s *Service) CreateUser(ctx context.Context, login string, passwordHash, salt []byte) (*model.User, error) {
	return s.repo.CreateUser(ctx, login, passwordHash, salt)
}

// Authenticate verifies credentials and returns user.
func (s *Service) Authenticate(ctx context.Context, login, password string) (*model.User, error) {
	user, err := s.repo.GetUserByLogin(ctx, login)
	if err != nil {
		if errors.Is(err, model.ErrUserNotFound) {
			return nil, model.ErrUnauthorized
		}
		return nil, err
	}

	if !auth.VerifyPassword([]byte(password), user.PasswordSalt, user.PasswordHash) {
		return nil, model.ErrUnauthorized
	}

	return user, nil
}

// parseSecretData parses JSON data string into map.
func parseSecretData(data string) map[string]any {
	if data == "" {
		return nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(data), &m); err != nil {
		return nil
	}
	return m
}

// CreateSecretFromRequest creates a secret from API request.
func (s *Service) CreateSecretFromRequest(ctx context.Context, userID uuid.UUID, req model.SecretRequest) (model.Secret, error) {
	now := time.Now()
	id := uuid.New()
	base := model.BaseSecret{
		ID:        id,
		UserID:    userID,
		ClientID:  id.String(),
		Metadata:  req.Metadata,
		CreatedAt: now,
		UpdatedAt: now,
	}

	data := parseSecretData(req.Data)
	secret := buildSecretFromData(req.Type, base, data, req.Data)

	return s.repo.CreateSecret(ctx, userID, secret)
}

// buildSecretFromData builds a secret from parsed data.
func buildSecretFromData(secretType model.SecretType, base model.BaseSecret, data map[string]any, rawData string) model.Secret {
	switch secretType {
	case model.TypeLogin:
		s := &model.LoginSecret{BaseSecret: base}
		if data != nil {
			if v, ok := data["login"].(string); ok {
				s.Login = v
			}
			if v, ok := data["password"].(string); ok {
				s.Password = v
			}
			if v, ok := data["url"].(string); ok {
				s.URL = v
			}
		}
		return s
	case model.TypeNote:
		return &model.NoteSecret{BaseSecret: base, Content: rawData}
	case model.TypeCard:
		s := &model.CardSecret{BaseSecret: base}
		if data != nil {
			if v, ok := data["number"].(string); ok {
				s.Number = v
			}
			if v, ok := data["holder_name"].(string); ok {
				s.HolderName = v
			}
			if v, ok := data["expiry_mm"].(string); ok {
				s.ExpiryMM = v
			}
			if v, ok := data["expiry_yy"].(string); ok {
				s.ExpiryYY = v
			}
			if v, ok := data["cvv"].(string); ok {
				s.CVV = v
			}
		}
		return s
	case model.TypeFile:
		s := &model.FileSecret{BaseSecret: base}
		if data != nil {
			if v, ok := data["filename"].(string); ok {
				s.Filename = v
			}
			if v, ok := data["mime"].(string); ok {
				s.MIME = v
			}
			if v, ok := data["size"].(float64); ok {
				s.Size = int64(v)
			}
			if v, ok := data["content"].(string); ok {
				if decoded, err := base64.StdEncoding.DecodeString(v); err == nil {
					s.Content = decoded
				}
			}
		}
		return s
	case model.TypeOTP:
		s := &model.OTPSecret{BaseSecret: base}
		if data != nil {
			if v, ok := data["secret"].(string); ok {
				s.Secret = v
			}
			if v, ok := data["type"].(string); ok {
				s.Type = v
			}
			if v, ok := data["digits"].(float64); ok {
				s.Digits = int(v)
			}
			if v, ok := data["period"].(float64); ok {
				s.Period = int(v)
			}
			if v, ok := data["counter"].(float64); ok {
				s.Counter = int64(v)
			}
			if v, ok := data["issuer"].(string); ok {
				s.Issuer = v
			}
			if v, ok := data["account"].(string); ok {
				s.Account = v
			}
		}
		return s
	default:
		// For unknown types, treat as NoteSecret (fallback)
		return &model.NoteSecret{BaseSecret: base, Content: rawData}
	}
}

// buildSecretFromDataMerge builds a secret merging new data with existing secret.
func buildSecretFromDataMerge(secretType model.SecretType, base model.BaseSecret, data map[string]any, rawData string, existing model.Secret) model.Secret {
	switch secretType {
	case model.TypeLogin:
		s := &model.LoginSecret{BaseSecret: base}
		if existing != nil {
			if es, ok := existing.(*model.LoginSecret); ok {
				s.Login = es.Login
				s.Password = es.Password
				s.URL = es.URL
			}
		}
		if data != nil {
			if v, ok := data["login"].(string); ok {
				s.Login = v
			}
			if v, ok := data["password"].(string); ok {
				s.Password = v
			}
			if v, ok := data["url"].(string); ok {
				s.URL = v
			}
		}
		return s
	case model.TypeNote:
		s := &model.NoteSecret{BaseSecret: base}
		if existing != nil {
			if es, ok := existing.(*model.NoteSecret); ok {
				s.Content = es.Content
			}
		}
		if rawData != "" {
			s.Content = rawData
		}
		return s
	case model.TypeCard:
		s := &model.CardSecret{BaseSecret: base}
		if existing != nil {
			if es, ok := existing.(*model.CardSecret); ok {
				s.Number = es.Number
				s.HolderName = es.HolderName
				s.ExpiryMM = es.ExpiryMM
				s.ExpiryYY = es.ExpiryYY
				s.CVV = es.CVV
			}
		}
		if data != nil {
			if v, ok := data["number"].(string); ok {
				s.Number = v
			}
			if v, ok := data["holder_name"].(string); ok {
				s.HolderName = v
			}
			if v, ok := data["expiry_mm"].(string); ok {
				s.ExpiryMM = v
			}
			if v, ok := data["expiry_yy"].(string); ok {
				s.ExpiryYY = v
			}
			if v, ok := data["cvv"].(string); ok {
				s.CVV = v
			}
		}
		return s
	case model.TypeFile:
		s := &model.FileSecret{BaseSecret: base}
		if existing != nil {
			if es, ok := existing.(*model.FileSecret); ok {
				s.Filename = es.Filename
				s.MIME = es.MIME
				s.Size = es.Size
				s.Content = es.Content
			}
		}
		if data != nil {
			if v, ok := data["filename"].(string); ok {
				s.Filename = v
			}
			if v, ok := data["mime"].(string); ok {
				s.MIME = v
			}
			if v, ok := data["size"].(float64); ok {
				s.Size = int64(v)
			}
			if v, ok := data["content"].(string); ok {
				if decoded, err := base64.StdEncoding.DecodeString(v); err == nil {
					s.Content = decoded
				}
			}
		}
		return s
	case model.TypeOTP:
		s := &model.OTPSecret{BaseSecret: base}
		if existing != nil {
			if es, ok := existing.(*model.OTPSecret); ok {
				s.Secret = es.Secret
				s.Type = es.Type
				s.Digits = es.Digits
				s.Period = es.Period
				s.Counter = es.Counter
				s.Issuer = es.Issuer
				s.Account = es.Account
			}
		}
		if data != nil {
			if v, ok := data["secret"].(string); ok {
				s.Secret = v
			}
			if v, ok := data["type"].(string); ok {
				s.Type = v
			}
			if v, ok := data["digits"].(float64); ok {
				s.Digits = int(v)
			}
			if v, ok := data["period"].(float64); ok {
				s.Period = int(v)
			}
			if v, ok := data["counter"].(float64); ok {
				s.Counter = int64(v)
			}
			if v, ok := data["issuer"].(string); ok {
				s.Issuer = v
			}
			if v, ok := data["account"].(string); ok {
				s.Account = v
			}
		}
		return s
	default:
		return &model.NoteSecret{BaseSecret: base, Content: rawData}
	}
}

// GetSecret retrieves a secret.
func (s *Service) GetSecret(ctx context.Context, userID, secretID uuid.UUID) (model.Secret, error) {
	return s.repo.GetSecret(ctx, userID, secretID)
}

// ListSecrets returns all secrets for user.
func (s *Service) ListSecrets(ctx context.Context, userID uuid.UUID) ([]model.Secret, error) {
	return s.repo.ListSecrets(ctx, userID)
}

// UpdateSecretFromRequest updates a secret from API request.
func (s *Service) UpdateSecretFromRequest(ctx context.Context, userID, secretID uuid.UUID, req model.SecretRequest) (model.Secret, error) {
	existing, err := s.repo.GetSecret(ctx, userID, secretID)
	if err != nil {
		return nil, err
	}

	base := model.BaseSecret{
		ID:        existing.GetID(),
		UserID:    userID,
		Metadata:  req.Metadata,
		CreatedAt: existing.GetCreatedAt(),
		UpdatedAt: time.Now(),
	}

	data := parseSecretData(req.Data)
	secret := buildSecretFromDataMerge(req.Type, base, data, req.Data, existing)

	return s.repo.UpdateSecret(ctx, userID, secretID, secret)
}

// DeleteSecret removes a secret by ID for the authenticated user.
func (s *Service) DeleteSecret(ctx context.Context, userID, secretID uuid.UUID) error {
	return s.repo.DeleteSecret(ctx, userID, secretID)
}

// SyncService handles data synchronization.
type SyncService struct {
	repo repository.Storage
}

// NewSyncService creates a new SyncService.
func NewSyncService(repo repository.Storage) *SyncService {
	return &SyncService{repo: repo}
}

// GetChanges returns changes since the given time.
func (s *SyncService) GetChanges(ctx context.Context, userID uuid.UUID, since time.Time) (*model.SyncResponse, error) {
	secrets, err := s.repo.GetChangesSince(ctx, userID, since)
	if err != nil {
		return nil, err
	}

	deleted, err := s.repo.GetDeletedSince(ctx, userID, since)
	if err != nil {
		return nil, err
	}

	updated := make([]model.SyncSecretResponse, 0, len(secrets))
	for _, sec := range secrets {
		data, err := model.MarshalSecretData(sec)
		if err != nil {
			return nil, fmt.Errorf("marshal secret: %w", err)
		}
		updated = append(updated, model.SyncSecretResponse{
			ID:       sec.GetID(),
			ClientID: sec.GetClientID(),
			Type:     sec.SecretType(),
			Metadata: sec.GetMetadata(),
			Data:     data,
		})
	}

	return &model.SyncResponse{Updated: updated, Deleted: deleted, SyncAt: time.Now()}, nil
}

// PostChanges processes incoming sync changes.
func (s *SyncService) PostChanges(ctx context.Context, userID uuid.UUID, req model.SyncRequest) (*model.SyncResult, error) {
	synced := 0
	now := time.Now()

	for _, secret := range req.Secrets {
		secretType := secret.Type
		if secretType == "" {
			secretType = model.TypeNote
		}

		base := model.BaseSecret{
			ID:        uuid.New(),
			UserID:    userID,
			ClientID:  secret.ClientID,
			Metadata:  secret.Metadata,
			CreatedAt: now,
			UpdatedAt: now,
		}

		data := parseSecretData(secret.Data)
		sec := buildSecretFromData(secretType, base, data, secret.Data)

		// Use UpsertSecret for idempotent sync by client_id
		_, _, err := s.repo.UpsertSecret(ctx, userID, sec)
		if err != nil {
			return nil, fmt.Errorf("upsert secret: %w", err)
		}
		synced++
	}

	return &model.SyncResult{Synced: synced, SyncAt: now}, nil
}
