// Package auth provides additional tests for auth functions.
package auth

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestGenerateSalt(t *testing.T) {
	salt, err := GenerateSalt()
	if err != nil {
		t.Fatalf("GenerateSalt failed: %v", err)
	}
	if len(salt) == 0 {
		t.Error("Salt should not be empty")
	}
}

func TestGenerateSaltDifferent(t *testing.T) {
	salt1, _ := GenerateSalt()
	salt2, _ := GenerateSalt()
	if string(salt1) == string(salt2) {
		t.Error("Salts should be different")
	}
}

func TestHashPassword(t *testing.T) {
	salt, _ := GenerateSalt()
	hash, err := HashPassword([]byte("password123"), salt)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if len(hash) == 0 {
		t.Error("Hash should not be empty")
	}
}

func TestHashPasswordEmpty(t *testing.T) {
	salt, _ := GenerateSalt()
	hash, err := HashPassword([]byte(""), salt)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if len(hash) == 0 {
		t.Error("Hash should not be empty even for empty password")
	}
}

func TestVerifyPassword(t *testing.T) {
	salt, _ := GenerateSalt()
	hash, _ := HashPassword([]byte("correctpassword"), salt)

	if !VerifyPassword([]byte("correctpassword"), salt, hash) {
		t.Error("VerifyPassword should return true for correct password")
	}

	if VerifyPassword([]byte("wrongpassword"), salt, hash) {
		t.Error("VerifyPassword should return false for wrong password")
	}
}

func TestVerifyPasswordEmpty(t *testing.T) {
	salt, _ := GenerateSalt()
	hash, _ := HashPassword([]byte(""), salt)

	if !VerifyPassword([]byte(""), salt, hash) {
		t.Error("VerifyPassword should return true for empty password")
	}
}

func TestContextWithClaims(t *testing.T) {
	claims := &TokenClaims{
		UserID: uuid.New(),
		Login:  "testuser",
	}

	ctx := ContextWithClaims(context.Background(), claims)
	if ctx == nil {
		t.Error("ContextWithClaims should return non-nil")
	}
}

func TestClaimsFromContext(t *testing.T) {
	userID := uuid.New()
	claims := &TokenClaims{
		UserID: userID,
		Login:  "testuser2",
	}

	ctx := ContextWithClaims(context.Background(), claims)
	retrieved, ok := ClaimsFromContext(ctx)

	if !ok {
		t.Error("ClaimsFromContext should return true")
	}
	if retrieved.UserID != userID {
		t.Errorf("UserID mismatch")
	}
}

func TestClaimsFromContextNil(t *testing.T) {
	ctx := context.Background()
	_, ok := ClaimsFromContext(ctx)
	if ok {
		t.Error("ClaimsFromContext should return false for empty context")
	}
}

func TestIsDev(t *testing.T) {
	svc := New(Config{
		SecretKey: []byte("test"),
		Issuer:    "test",
		RunEnv:    "dev",
	})

	if !svc.IsDev() {
		t.Error("IsDev should return true for dev env")
	}

	svc2 := New(Config{
		SecretKey: []byte("test"),
		Issuer:    "test",
		RunEnv:    "prod",
	})

	if svc2.IsDev() {
		t.Error("IsDev should return false for prod env")
	}
}

func TestNewService(t *testing.T) {
	svc := New(Config{
		SecretKey: []byte("test-secret-key-for-testing"),
		Issuer:    "test-issuer",
		RunEnv:    "test",
	})

	if svc == nil {
		t.Error("New should return non-nil")
	}
}

func TestGenerateToken(t *testing.T) {
	svc := New(Config{
		SecretKey: []byte("test-secret-key-for-testing"),
		Issuer:    "test-issuer",
		RunEnv:    "test",
	})

	token, err := svc.GenerateToken(uuid.New(), "testuser")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	if token == "" {
		t.Error("Token should not be empty")
	}
}

func TestValidateToken(t *testing.T) {
	svc := New(Config{
		SecretKey: []byte("test-secret-key-for-testing"),
		Issuer:    "test-issuer",
		RunEnv:    "test",
	})

	userID := uuid.New()
	token, _ := svc.GenerateToken(userID, "testuser")
	validated, err := svc.ValidateToken(token)

	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}
	if validated.UserID != userID {
		t.Errorf("UserID mismatch")
	}
}

func TestValidateTokenInvalid(t *testing.T) {
	svc := New(Config{
		SecretKey: []byte("test-secret-key-for-testing"),
		Issuer:    "test-issuer",
		RunEnv:    "test",
	})

	_, err := svc.ValidateToken("invalid-token")
	if err == nil {
		t.Error("ValidateToken should fail for invalid token")
	}
}

func TestValidateTokenEmpty(t *testing.T) {
	svc := New(Config{
		SecretKey: []byte("test-secret-key-for-testing"),
		Issuer:    "test-issuer",
		RunEnv:    "test",
	})

	_, err := svc.ValidateToken("")
	if err == nil {
		t.Error("ValidateToken should fail for empty token")
	}
}
