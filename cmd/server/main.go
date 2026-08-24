// Package main is the entry point for GophKeeper server.
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"

	"github.com/tradekmv/gophkeeper.git/internal/auth"
	"github.com/tradekmv/gophkeeper.git/internal/config"
	"github.com/tradekmv/gophkeeper.git/internal/grpcserver"
	"github.com/tradekmv/gophkeeper.git/internal/repository"
	"github.com/tradekmv/gophkeeper.git/pkg/logger"
	"github.com/tradekmv/gophkeeper.git/pkg/registry"
)

var (
	buildVersion = "dev"
	buildDate    = "N/A"
	buildCommit  = "N/A"
)

func main() {
	bi := GetBuildInfo()
	fmt.Printf("GophKeeper Server v%s (%s)\nBuild: %s\n\n", bi.Version, bi.Date, bi.Commit)

	cfg := config.Load()
	log := logger.New("info")

	if err := cfg.Validate(); err != nil {
		log.Fatalf("config validation: %v", err)
	}

	reg := registry.New()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize database
	store, err := repository.NewPostgresStorage(ctx, cfg.DatabaseURI, []byte(cfg.EncryptionKey))
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	reg.Register(store)
	log.Printf("✓ database connected")

	// Initialize auth service
	authSvc := auth.New(auth.Config{
		SecretKey: []byte(cfg.AuthSecretKey),
		Issuer:    "gophkeeper",
		RunEnv:    cfg.RunEnv,
	})

	// Start gRPC server
	grpcLog := &grpcLogger{log: log}

	grpcCfg := grpcserver.Config{
		Address:          cfg.GRPCAddress,
		EnableLogging:    true,
		EnableReflection: cfg.EnableGRPCReflection,
		TLSCertFile:      cfg.TLSCert,
		TLSKeyFile:       cfg.TLSKey,
		TLSCAFile:        cfg.TLSCA,
	}

	server, err := grpcserver.NewGRPCServer(grpcCfg, store, authSvc, grpcLog)
	if err != nil {
		log.Fatalf("gRPC server: %v", err)
	}

	lis, err := net.Listen("tcp", cfg.GRPCAddress)
	if err != nil {
		log.Fatalf("gRPC listen: %v", err)
	}

	// Graceful shutdown
	shutdownCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT, syscall.SIGQUIT)
	defer stop()

	tlsMode := "insecure"
	if cfg.TLSCert != "" {
		tlsMode = "TLS"
	}
	log.Printf("✓ gRPC server on %s (reflection=%v, %s)", lis.Addr(), cfg.EnableGRPCReflection, tlsMode)

	go func() {
		if err := server.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			log.Errorf("gRPC serve: %v", err)
		}
	}()

	// Wait for shutdown signal
	<-shutdownCtx.Done()
	log.Printf("shutting down...")

	server.GracefulStop()

	if err := reg.CloseAll(); err != nil {
		log.Errorf("cleanup: %v", err)
	}

	log.Printf("✓ server stopped")
}

// grpcLogger adapts logger.Logger to grpcserver.Logger
type grpcLogger struct {
	log *logger.Logger
}

func (l *grpcLogger) Printf(format string, v ...any) {
	l.log.Printf(format, v...)
}

// GetBuildInfo returns current build information
func GetBuildInfo() BuildInfo {
	return BuildInfo{
		Version: buildVersion,
		Date:    buildDate,
		Commit:  buildCommit,
	}
}

// BuildInfo holds server build metadata
type BuildInfo struct {
	Version string
	Date    string
	Commit  string
}
