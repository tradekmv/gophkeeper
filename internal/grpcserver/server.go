// Package grpcserver provides gRPC server implementation.
package grpcserver

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/tradekmv/gophkeeper.git/internal/auth"
	"github.com/tradekmv/gophkeeper.git/internal/model"
	"github.com/tradekmv/gophkeeper.git/internal/repository"
	"github.com/tradekmv/gophkeeper.git/internal/service"
	pbv1 "github.com/tradekmv/gophkeeper.git/proto/api/v1"
)

// Logger interface for logging
type Logger interface {
	Printf(format string, v ...any)
}

// StdLogger implements Logger using fmt
type StdLogger struct{}

func (l *StdLogger) Printf(format string, v ...any) {
	fmt.Printf(format+"\n", v...)
}

// Config holds server configuration
type Config struct {
	TLSCertFile      string
	TLSKeyFile       string
	TLSCAFile        string
	Address          string
	EnableLogging    bool
	EnableMetrics    bool
	EnableReflection bool
}

// Server implements all gRPC services
type Server struct {
	pbv1.UnimplementedAuthServiceServer
	pbv1.UnimplementedSecretsServiceServer
	pbv1.UnimplementedSyncServiceServer

	secretsSvc *service.Service
	syncSvc    *service.SyncService
	authSvc    *auth.Service
	logger     Logger
}

// NewServer creates a new gRPC server
func NewServer(store repository.Storage, authSvc *auth.Service, logger Logger) *Server {
	return &Server{
		secretsSvc: service.New(store, authSvc),
		syncSvc:    service.NewSyncService(store),
		authSvc:    authSvc,
		logger:     logger,
	}
}

// NewGRPCServer creates a configured *grpc.Server
func NewGRPCServer(cfg Config, store repository.Storage, authSvc *auth.Service, logger Logger) (*grpc.Server, error) {
	opts := []grpc.ServerOption{}

	// TLS credentials
	if cfg.TLSCertFile != "" && cfg.TLSKeyFile != "" {
		creds, err := loadTLSCredentials(cfg.TLSCertFile, cfg.TLSKeyFile, cfg.TLSCAFile)
		if err != nil {
			return nil, fmt.Errorf("TLS credentials: %w", err)
		}
		opts = append(opts, grpc.Creds(creds))
		logger.Printf("TLS enabled: cert=%s, key=%s", cfg.TLSCertFile, cfg.TLSKeyFile)
	} else {
		opts = append(opts, grpc.Creds(insecure.NewCredentials()))
		logger.Printf("gRPC running without TLS")
	}

	// Interceptor chain
	interceptors := []grpc.UnaryServerInterceptor{}

	if cfg.EnableLogging {
		interceptors = append(interceptors, loggingInterceptor(logger))
	}

	if cfg.EnableMetrics {
		interceptors = append(interceptors, metricsInterceptor())
	}

	// Auth interceptor (always last)
	interceptors = append(interceptors, authInterceptor(authSvc))

	opts = append(opts, grpc.ChainUnaryInterceptor(interceptors...))

	server := grpc.NewServer(opts...)

	// Create and register services
	srv := NewServer(store, authSvc, logger)
	pbv1.RegisterAuthServiceServer(server, srv)
	pbv1.RegisterSecretsServiceServer(server, srv)
	pbv1.RegisterSyncServiceServer(server, srv)

	// Enable reflection for tooling (grpcurl, evans)
	if cfg.EnableReflection {
		reflection.Register(server)
		logger.Printf("gRPC reflection enabled")
	}

	return server, nil
}

func loadTLSCredentials(certFile, keyFile, caFile string) (credentials.TransportCredentials, error) {
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, fmt.Errorf("load certificate: %w", err)
	}

	tlsCfg := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
		ClientAuth:   tls.NoClientCert,
	}

	if caFile != "" {
		caPEM, err := os.ReadFile(caFile)
		if err != nil {
			return nil, fmt.Errorf("read CA: %w", err)
		}
		certPool := x509.NewCertPool()
		if !certPool.AppendCertsFromPEM(caPEM) {
			return nil, errors.New("parse CA")
		}
		tlsCfg.ClientCAs = certPool
		tlsCfg.ClientAuth = tls.RequireAndVerifyClientCert
	}

	return credentials.NewTLS(tlsCfg), nil
}

// Interceptors

func authInterceptor(authSvc *auth.Service) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		// Skip auth for auth endpoints
		switch info.FullMethod {
		case "/api.v1.AuthService/Register",
			"/api.v1.AuthService/Login",
			"/api.v1.AuthService/Logout":
			return handler(ctx, req)
		}

		// Extract token from metadata
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "no metadata")
		}

		token := ""
		if values := md.Get("authorization"); len(values) > 0 {
			token = values[0]
		}
		if token == "" {
			return nil, status.Error(codes.Unauthenticated, "no authorization")
		}

		// Remove "Bearer " prefix if present
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		claims, err := authSvc.ValidateToken(token)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}

		ctx = auth.ContextWithClaims(ctx, claims)
		return handler(ctx, req)
	}
}

func metadataFromContext(ctx context.Context) (map[string]string, bool) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, false
	}
	result := make(map[string]string)
	for key, values := range md {
		if len(values) > 0 {
			result[key] = values[0]
		}
	}
	return result, len(result) > 0
}

func getMDValue(md map[string]string, key string) string {
	if v, ok := md[key]; ok {
		return v
	}
	// Also check lowercase authorization
	if key == "authorization" {
		if v, ok := md["authorization"]; ok {
			return v
		}
	}
	return ""
}

func loggingInterceptor(logger Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()

		var clientIP string
		if p, ok := peer.FromContext(ctx); ok {
			clientIP = p.Addr.String()
		}

		logger.Printf("[gRPC] → %s from %s", info.FullMethod, clientIP)

		resp, err := handler(ctx, req)

		elapsed := time.Since(start)
		if err != nil {
			st, _ := status.FromError(err)
			logger.Printf("[gRPC] ← %s %s (%v)", info.FullMethod, st.Code(), elapsed)
		} else {
			logger.Printf("[gRPC] ← %s OK (%v)", info.FullMethod, elapsed)
		}

		return resp, err
	}
}

// metricsInterceptor is a placeholder for metrics collection.
// Currently accumulates counters but does not expose them (no prometheus endpoint).
// TODO: integrate with prometheus client for actual metrics exposure.
func metricsInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		return handler(ctx, req)
	}
}

// AuthService

func (s *Server) Register(ctx context.Context, req *pbv1.RegisterRequest) (*pbv1.RegisterResponse, error) {
	if req.Login == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "login and password required")
	}

	salt, err := auth.GenerateSalt()
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate salt")
	}

	hash, err := auth.HashPassword([]byte(req.Password), salt)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to hash password")
	}

	user, err := s.secretsSvc.CreateUser(ctx, req.Login, hash, salt)
	if err != nil {
		if errors.Is(err, model.ErrUserExists) {
			return nil, status.Error(codes.AlreadyExists, "user already exists")
		}
		return nil, status.Error(codes.Internal, "failed to create user")
	}

	token, err := s.authSvc.GenerateToken(user.ID, user.Login)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate token")
	}

	return &pbv1.RegisterResponse{
		Id:        user.ID.String(),
		Login:     user.Login,
		CreatedAt: timestampToProto(user.CreatedAt),
		Token:     token,
	}, nil
}

func (s *Server) Login(ctx context.Context, req *pbv1.LoginRequest) (*pbv1.LoginResponse, error) {
	if req.Login == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "login and password required")
	}

	user, err := s.secretsSvc.Authenticate(ctx, req.Login, req.Password)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}

	token, err := s.authSvc.GenerateToken(user.ID, user.Login)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate token")
	}

	return &pbv1.LoginResponse{
		Id:        user.ID.String(),
		Login:     user.Login,
		CreatedAt: timestampToProto(user.CreatedAt),
		Token:     token,
	}, nil
}

// Logout is a no-op for stateless JWT auth.
// JWT tokens are self-contained and cannot be revoked without a blacklist.
// Clients should discard the token locally (see client.LogoutAction).
// A stolen token remains valid until expiry (24h by default).
// For token revocation, add JTI blacklist (DB/Redis) checked in ValidateToken,
// or implement short TTL + refresh tokens.
func (s *Server) Logout(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

// SecretsService

func (s *Server) ListSecrets(ctx context.Context, req *pbv1.ListSecretsRequest) (*pbv1.ListSecretsResponse, error) {
	claims, err := s.getClaims(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	secrets, err := s.secretsSvc.ListSecrets(ctx, claims.UserID)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	pbSecrets := make([]*pbv1.Secret, len(secrets))
	for i, sec := range secrets {
		pbSecrets[i] = secretToProto(sec)
	}

	return &pbv1.ListSecretsResponse{Secrets: pbSecrets}, nil
}

func (s *Server) GetSecret(ctx context.Context, req *pbv1.GetSecretRequest) (*pbv1.GetSecretResponse, error) {
	claims, err := s.getClaims(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid id")
	}

	secret, err := s.secretsSvc.GetSecret(ctx, claims.UserID, id)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return &pbv1.GetSecretResponse{Secret: secretToProto(secret)}, nil
}

func (s *Server) CreateSecret(ctx context.Context, req *pbv1.CreateSecretRequest) (*pbv1.CreateSecretResponse, error) {
	claims, err := s.getClaims(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	secretType := protoToSecretType(req.Type)

	secret, err := s.secretsSvc.CreateSecretFromRequest(ctx, claims.UserID, model.SecretRequest{
		Type:     secretType,
		Metadata: req.Metadata,
		Data:     req.Data,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pbv1.CreateSecretResponse{Secret: secretToProto(secret)}, nil
}

func (s *Server) UpdateSecret(ctx context.Context, req *pbv1.UpdateSecretRequest) (*pbv1.UpdateSecretResponse, error) {
	claims, err := s.getClaims(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid id")
	}

	secret, err := s.secretsSvc.UpdateSecretFromRequest(ctx, claims.UserID, id, model.SecretRequest{
		Type:     protoToSecretType(req.Type),
		Metadata: req.Metadata,
		Data:     req.Data,
	})
	if err != nil {
		if err == model.ErrSecretNotFound {
			return nil, status.Error(codes.NotFound, "secret not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pbv1.UpdateSecretResponse{Secret: secretToProto(secret)}, nil
}

func (s *Server) DeleteSecret(ctx context.Context, req *pbv1.DeleteSecretRequest) (*emptypb.Empty, error) {
	claims, err := s.getClaims(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid id")
	}

	if err := s.secretsSvc.DeleteSecret(ctx, claims.UserID, id); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &emptypb.Empty{}, nil
}

// SyncService

func (s *Server) GetSync(ctx context.Context, req *pbv1.GetSyncRequest) (*pbv1.GetSyncResponse, error) {
	claims, err := s.getClaims(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	var since time.Time
	if req.Since != nil {
		since = req.Since.AsTime()
	}

	resp, err := s.syncSvc.GetChanges(ctx, claims.UserID, since)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	pbSecrets := make([]*pbv1.Secret, len(resp.Updated))
	for i, sec := range resp.Updated {
		pbSecrets[i] = syncSecretToProto(sec)
	}

	return &pbv1.GetSyncResponse{
		Updated: pbSecrets,
		Deleted: resp.Deleted,
		SyncAt:  timestampToProto(resp.SyncAt),
	}, nil
}

func (s *Server) PostSync(ctx context.Context, req *pbv1.PostSyncRequest) (*pbv1.PostSyncResponse, error) {
	claims, err := s.getClaims(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	// Convert proto secrets to model
	secrets := make([]model.SyncSecret, len(req.Secrets))
	for i, sec := range req.Secrets {
		secrets[i] = model.SyncSecret{
			ClientID: sec.ClientId,
			Type:     model.SecretType(sec.Type),
			Metadata: sec.Metadata,
			Data:     sec.Data,
		}
	}

	result, err := s.syncSvc.PostChanges(ctx, claims.UserID, model.SyncRequest{Secrets: secrets})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pbv1.PostSyncResponse{Synced: int32(result.Synced)}, nil
}

// Helpers

func (s *Server) getClaims(ctx context.Context) (*auth.TokenClaims, error) {
	claims, ok := auth.ClaimsFromContext(ctx)
	if !ok || claims == nil {
		return nil, errors.New("no claims in context")
	}
	return claims, nil
}

func secretToProto(secret model.Secret) *pbv1.Secret {
	if secret == nil {
		return nil
	}
	data, _ := model.MarshalSecretData(secret)
	return &pbv1.Secret{
		Id:        secret.GetID().String(),
		Type:      secretTypeToProto(secret.SecretType()),
		Metadata:  secret.GetMetadata(),
		Data:      data,
		CreatedAt: timestampToProto(secret.GetCreatedAt()),
		UpdatedAt: timestampToProto(secret.GetUpdatedAt()),
	}
}

func syncSecretToProto(s model.SyncSecretResponse) *pbv1.Secret {
	return &pbv1.Secret{
		Id:       s.ID.String(),
		Type:     secretTypeToProto(s.Type),
		Metadata: s.Metadata,
		Data:     s.Data,
	}
}

func secretTypeToProto(t model.SecretType) pbv1.SecretType {
	switch t {
	case model.TypeLogin:
		return pbv1.SecretType_SECRET_TYPE_LOGIN
	case model.TypeNote:
		return pbv1.SecretType_SECRET_TYPE_NOTE
	case model.TypeCard:
		return pbv1.SecretType_SECRET_TYPE_CARD
	case model.TypeOTP:
		return pbv1.SecretType_SECRET_TYPE_OTP
	case model.TypeFile:
		return pbv1.SecretType_SECRET_TYPE_FILE
	default:
		return pbv1.SecretType_SECRET_TYPE_UNSPECIFIED
	}
}

func protoToSecretType(t pbv1.SecretType) model.SecretType {
	switch t {
	case pbv1.SecretType_SECRET_TYPE_LOGIN:
		return model.TypeLogin
	case pbv1.SecretType_SECRET_TYPE_NOTE:
		return model.TypeNote
	case pbv1.SecretType_SECRET_TYPE_CARD:
		return model.TypeCard
	case pbv1.SecretType_SECRET_TYPE_OTP:
		return model.TypeOTP
	case pbv1.SecretType_SECRET_TYPE_FILE:
		return model.TypeFile
	default:
		return model.TypeNote
	}
}

func timestampToProto(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}
	return timestamppb.New(t)
}
