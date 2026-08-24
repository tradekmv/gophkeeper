// Package model defines data structures for GophKeeper.
package model

import (
	"encoding/base64"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// SecretType represents the type of stored secret.
type SecretType string

const (
	TypeLogin SecretType = "login"
	TypeNote  SecretType = "note"
	TypeCard  SecretType = "card"
	TypeFile  SecretType = "file"
	TypeOTP   SecretType = "otp"
)

// Secret is the base interface for all secret types.
type Secret interface {
	GetID() uuid.UUID
	GetUserID() uuid.UUID
	GetClientID() string
	GetMetadata() string
	SetMetadata(string)
	GetCreatedAt() time.Time
	GetUpdatedAt() time.Time
	SecretType() SecretType
}

// BaseSecret contains common fields for all secrets.
type BaseSecret struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	ClientID  string // Client-generated ID for sync idempotency
	Metadata  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (b BaseSecret) GetID() uuid.UUID        { return b.ID }
func (b BaseSecret) GetUserID() uuid.UUID    { return b.UserID }
func (b BaseSecret) GetClientID() string     { return b.ClientID }
func (b BaseSecret) GetMetadata() string     { return b.Metadata }
func (b *BaseSecret) SetMetadata(m string)   { b.Metadata = m }
func (b BaseSecret) GetCreatedAt() time.Time { return b.CreatedAt }
func (b BaseSecret) GetUpdatedAt() time.Time { return b.UpdatedAt }

// LoginSecret represents login/password credentials.
type LoginSecret struct {
	BaseSecret
	Login    string `json:"login"`
	Password string `json:"password"`
	URL      string `json:"url,omitempty"`
}

func (LoginSecret) SecretType() SecretType { return TypeLogin }

// NoteSecret represents arbitrary text data.
type NoteSecret struct {
	BaseSecret
	Content string `json:"content"`
}

func (NoteSecret) SecretType() SecretType { return TypeNote }

// CardSecret represents bank card information.
type CardSecret struct {
	BaseSecret
	Number     string `json:"number"`
	HolderName string `json:"holder_name"`
	ExpiryMM   string `json:"expiry_mm"`
	ExpiryYY   string `json:"expiry_yy"`
	CVV        string `json:"cvv"`
}

func (CardSecret) SecretType() SecretType { return TypeCard }

// FileSecret represents binary data.
type FileSecret struct {
	BaseSecret
	Filename string `json:"filename"`
	MIME     string `json:"mime"`
	Size     int64  `json:"size"`
	Content  []byte `json:"-"`
}

func (FileSecret) SecretType() SecretType { return TypeFile }

// MarshalJSON implements json.Marshaler for FileSecret to include Content as base64.
func (s FileSecret) MarshalJSON() ([]byte, error) {
	type fileSecretAlias FileSecret
	alias := struct {
		fileSecretAlias
		Content string `json:"content"`
	}{
		fileSecretAlias: fileSecretAlias(s),
		Content:         base64.StdEncoding.EncodeToString(s.Content),
	}
	return json.Marshal(alias)
}

// OTPSecret represents one-time password configuration.
type OTPSecret struct {
	BaseSecret
	Secret  string `json:"secret"`
	Type    string `json:"type"`
	Digits  int    `json:"digits"`
	Period  int    `json:"period"`
	Counter int64  `json:"counter,omitempty"`
	Issuer  string `json:"issuer,omitempty"`
	Account string `json:"account,omitempty"`
}

func (OTPSecret) SecretType() SecretType { return TypeOTP }

// MarshalSecret marshals a secret to JSON.
func MarshalSecret(s Secret) ([]byte, error) {
	return json.Marshal(s)
}

// MarshalSecretData marshals secret data to JSON string.
func MarshalSecretData(s Secret) (string, error) {
	switch v := s.(type) {
	case *LoginSecret:
		data, err := json.Marshal(map[string]any{
			"login":    v.Login,
			"password": v.Password,
			"url":      v.URL,
		})
		if err != nil {
			return "", err
		}
		return string(data), nil
	case *NoteSecret:
		return v.Content, nil
	case *CardSecret:
		data, err := json.Marshal(map[string]any{
			"number":      v.Number,
			"holder_name": v.HolderName,
			"expiry_mm":   v.ExpiryMM,
			"expiry_yy":   v.ExpiryYY,
			"cvv":         v.CVV,
		})
		if err != nil {
			return "", err
		}
		return string(data), nil
	case *FileSecret:
		data, err := json.Marshal(map[string]any{
			"filename": v.Filename,
			"mime":     v.MIME,
			"size":     v.Size,
			"content":  base64.StdEncoding.EncodeToString(v.Content),
		})
		if err != nil {
			return "", err
		}
		return string(data), nil
	case *OTPSecret:
		data, err := json.Marshal(map[string]any{
			"secret":  v.Secret,
			"type":    v.Type,
			"digits":  v.Digits,
			"period":  v.Period,
			"issuer":  v.Issuer,
			"account": v.Account,
		})
		if err != nil {
			return "", err
		}
		return string(data), nil
	default:
		return "", nil
	}
}

// User represents an authenticated user.
type User struct {
	ID           uuid.UUID
	Login        string
	PasswordHash []byte
	PasswordSalt []byte
	CreatedAt    time.Time
}

// UserResponse is the safe user representation.
type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	Login     string    `json:"login"`
	CreatedAt time.Time `json:"created_at"`
}

// ToResponse converts User to safe UserResponse.
func (u *User) ToResponse() *UserResponse {
	return &UserResponse{ID: u.ID, Login: u.Login, CreatedAt: u.CreatedAt}
}

// SyncRequest represents a sync request.
type SyncRequest struct {
	LastSyncAt time.Time    `json:"last_sync_at"`
	Secrets    []SyncSecret `json:"secrets,omitempty"`
}

// SyncSecret represents a secret in sync request.
type SyncSecret struct {
	ClientID string     `json:"client_id"`
	Type     SecretType `json:"type"`
	Metadata string     `json:"metadata,omitempty"`
	Data     string     `json:"data,omitempty"`
}

// SyncResponse represents server sync response.
type SyncResponse struct {
	Updated []SyncSecretResponse `json:"updated,omitempty"`
	Deleted []string             `json:"deleted,omitempty"`
	SyncAt  time.Time            `json:"sync_at"`
}

// SyncSecretResponse represents a secret in sync response.
type SyncSecretResponse struct {
	ClientID string     `json:"client_id,omitempty"`
	ID       uuid.UUID  `json:"id"`
	Type     SecretType `json:"type"`
	Metadata string     `json:"metadata,omitempty"`
	Data     string     `json:"data,omitempty"`
}

// ModelError represents a model error.
type ModelError struct {
	Code string
	Msg  string
}

func (e *ModelError) Error() string {
	return e.Code + ": " + e.Msg
}

// Is implements errors.Is for ModelError.
func (e *ModelError) Is(target error) bool {
	if t, ok := target.(*ModelError); ok {
		return e.Code == t.Code
	}
	return false
}

var (
	ErrSecretNotFound = &ModelError{Code: "SECRET_NOT_FOUND", Msg: "secret not found"}
	ErrUserNotFound   = &ModelError{Code: "USER_NOT_FOUND", Msg: "user not found"}
	ErrUserExists     = &ModelError{Code: "USER_EXISTS", Msg: "user already exists"}
	ErrUnauthorized   = &ModelError{Code: "UNAUTHORIZED", Msg: "unauthorized"}
)

// RegisterRequest represents user registration request.
type RegisterRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// LoginRequest represents user login request.
type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// ErrorResponse represents API error response.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// SecretRequest represents API request for secret operations.
type SecretRequest struct {
	Type     SecretType `json:"type"`
	Metadata string     `json:"metadata,omitempty"`
	Data     string     `json:"data,omitempty"`
}

// SecretResponse represents API response for secret operations.
type SecretResponse struct {
	ID        uuid.UUID  `json:"id"`
	ClientID  string     `json:"client_id,omitempty"`
	Type      SecretType `json:"type"`
	Metadata  string     `json:"metadata,omitempty"`
	Data      string     `json:"data,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// SyncResult represents the result of a sync operation.
type SyncResult struct {
	Synced int       `json:"synced"`
	SyncAt time.Time `json:"sync_at"`
}
