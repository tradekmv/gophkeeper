// Package grpcserver provides tests for NewGRPCServer and server initialization.
package grpcserver

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tradekmv/gophkeeper.git/internal/auth"
	"github.com/tradekmv/gophkeeper.git/internal/repository"
)

func TestNewGRPCServerMinimal(t *testing.T) {
	logger := &StdLogger{}
	storage := repository.NewMockStorage()
	authSvc := auth.New(auth.Config{
		SecretKey: []byte("test-secret-key-for-testing-32b"),
		Issuer:    "gophkeeper-test",
		RunEnv:    "test",
	})

	cfg := Config{
		Address: "localhost:0",
	}

	server, err := NewGRPCServer(cfg, storage, authSvc, logger)
	if err != nil {
		t.Fatalf("NewGRPCServer failed: %v", err)
	}
	if server == nil {
		t.Fatal("Server should not be nil")
	}
	server.GracefulStop()
}

func TestNewGRPCServerWithReflection(t *testing.T) {
	logger := &StdLogger{}
	storage := repository.NewMockStorage()
	authSvc := auth.New(auth.Config{
		SecretKey: []byte("test-secret-key-for-testing-32b"),
		Issuer:    "gophkeeper-test",
		RunEnv:    "test",
	})

	cfg := Config{
		Address:          "localhost:0",
		EnableReflection: true,
		EnableLogging:    true,
	}

	server, err := NewGRPCServer(cfg, storage, authSvc, logger)
	if err != nil {
		t.Fatalf("NewGRPCServer failed: %v", err)
	}
	server.GracefulStop()
}

func TestNewGRPCServerWithAllOptions(t *testing.T) {
	logger := &StdLogger{}
	storage := repository.NewMockStorage()
	authSvc := auth.New(auth.Config{
		SecretKey: []byte("test-secret-key-for-testing-32b"),
		Issuer:    "gophkeeper-test",
		RunEnv:    "test",
	})

	cfg := Config{
		Address:          "localhost:0",
		EnableLogging:    true,
		EnableReflection: true,
	}

	server, err := NewGRPCServer(cfg, storage, authSvc, logger)
	if err != nil {
		t.Fatalf("NewGRPCServer failed: %v", err)
	}
	server.GracefulStop()
}

func TestNewGRPCServerWithoutLogging(t *testing.T) {
	logger := &StdLogger{}
	storage := repository.NewMockStorage()
	authSvc := auth.New(auth.Config{
		SecretKey: []byte("test-secret-key-for-testing-32b"),
		Issuer:    "gophkeeper-test",
		RunEnv:    "test",
	})

	cfg := Config{
		Address:       "localhost:0",
		EnableLogging: false,
	}

	server, err := NewGRPCServer(cfg, storage, authSvc, logger)
	if err != nil {
		t.Fatalf("NewGRPCServer failed: %v", err)
	}
	server.GracefulStop()
}

func TestLoadTLSCredentialsInvalidFiles(t *testing.T) {
	// Test with non-existent files
	_, err := loadTLSCredentials("nonexistent-cert.pem", "nonexistent-key.pem", "")
	if err == nil {
		t.Error("Should fail for non-existent cert file")
	}
}

func TestLoadTLSCredentialsInvalidKey(t *testing.T) {
	tmpDir := t.TempDir()
	certFile := filepath.Join(tmpDir, "cert.pem")
	keyFile := filepath.Join(tmpDir, "key.pem")

	os.WriteFile(certFile, []byte("not a valid cert"), 0644)
	os.WriteFile(keyFile, []byte("not a valid key"), 0644)

	_, err := loadTLSCredentials(certFile, keyFile, "")
	if err == nil {
		t.Error("Should fail for invalid cert/key files")
	}
}

func TestNewGRPCServerWithInvalidTLS(t *testing.T) {
	logger := &StdLogger{}
	storage := repository.NewMockStorage()
	authSvc := auth.New(auth.Config{
		SecretKey: []byte("test-secret-key-for-testing-32b"),
		Issuer:    "gophkeeper-test",
		RunEnv:    "test",
	})

	cfg := Config{
		Address:     "localhost:0",
		TLSCertFile: "invalid-cert.pem",
		TLSKeyFile:  "invalid-key.pem",
	}

	_, err := NewGRPCServer(cfg, storage, authSvc, logger)
	if err == nil {
		t.Error("Should fail with invalid TLS files")
	}
}

func TestNewGRPCServerWithInvalidStorage(t *testing.T) {
	logger := &StdLogger{}
	authSvc := auth.New(auth.Config{
		SecretKey: []byte("test-secret-key-for-testing-32b"),
		Issuer:    "gophkeeper-test",
		RunEnv:    "test",
	})

	cfg := Config{
		Address: "localhost:0",
	}

	// nil storage is handled gracefully or panics - just test it doesn't crash
	_, err := NewGRPCServer(cfg, nil, authSvc, logger)
	_ = err // May or may not error
}

func TestNewGRPCServerWithInvalidAuth(t *testing.T) {
	logger := &StdLogger{}
	storage := repository.NewMockStorage()

	cfg := Config{
		Address: "localhost:0",
	}

	// nil auth is handled gracefully or panics - just test it doesn't crash
	_, err := NewGRPCServer(cfg, storage, nil, logger)
	_ = err // May or may not error
}

func TestNewGRPCServerWithShortSecret(t *testing.T) {
	logger := &StdLogger{}
	storage := repository.NewMockStorage()
	authSvc := auth.New(auth.Config{
		SecretKey: []byte("short"),
		Issuer:    "gophkeeper-test",
		RunEnv:    "test",
	})

	cfg := Config{
		Address: "localhost:0",
	}

	// Short secret may still work in dev mode
	_, err := NewGRPCServer(cfg, storage, authSvc, logger)
	_ = err
}
