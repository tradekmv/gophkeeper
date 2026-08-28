// Package client provides gRPC API client for GophKeeper.
package client

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/tradekmv/gophkeeper.git/internal/model"
	"github.com/tradekmv/gophkeeper.git/proto/api/v1"
)

// Config holds client configuration
type Config struct {
	BaseURL    string `json:"base_url"`
	AuthToken  string `json:"auth_token"`
	LastSyncAt string `json:"last_sync_at"`
}

// APIClient handles gRPC communication with the server.
type APIClient struct {
	BaseURL    string
	authToken  string
	authMu     sync.RWMutex // protects authToken
	config     Config
	configPath string
	TLS        bool
	grpcAddr   string

	// gRPC connection
	conn *grpc.ClientConn

	// gRPC clients
	authSvc    v1.AuthServiceClient
	secretsSvc v1.SecretsServiceClient
	syncSvc    v1.SyncServiceClient
}

// Option configures APIClient via Functional Options pattern.
type Option func(*APIClient)

// WithConfigPath sets custom config file path. Default: ~/.gophkeeper.json
func WithConfigPath(path string) Option {
	return func(a *APIClient) {
		a.configPath = path
	}
}

// WithTLS enables TLS connection. Default: false (insecure).
func WithTLS(enabled bool) Option {
	return func(a *APIClient) {
		a.TLS = enabled
	}
}

// WithAddress sets gRPC server address directly (overrides baseURL parsing).
func WithAddress(addr string) Option {
	return func(a *APIClient) {
		a.grpcAddr = addr
	}
}

// New creates an APIClient with given server address and optional configuration.
// Accepts Functional Options: WithTLS, WithConfigPath, WithAddress.
//
// Example:
//
//	api, err := client.New("localhost:9090", client.WithTLS(true), client.WithConfigPath("/tmp/cfg.json"))
func New(baseURL string, opts ...Option) (*APIClient, error) {
	api := &APIClient{
		BaseURL: baseURL,
	}

	for _, opt := range opts {
		opt(api)
	}

	// Default config path
	if api.configPath == "" {
		home, _ := os.UserHomeDir()
		api.configPath = filepath.Join(home, ".gophkeeper.json")
	}

	// Compute gRPC address from baseURL (unless WithAddress was provided)
	if api.grpcAddr == "" {
		grpcAddr := strings.TrimPrefix(baseURL, "http://")
		grpcAddr = strings.TrimPrefix(grpcAddr, "https://")
		api.grpcAddr = grpcAddr
	}

	api.LoadConfig()
	if err := api.connect(api.grpcAddr); err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}

	return api, nil
}

// NewWithConfig creates API client with config persistence.
// Deprecated: use New(addr, WithConfigPath(path)) instead.
func NewWithConfig(baseURL string, configPath string) (*APIClient, error) {
	return New(baseURL, WithConfigPath(configPath))
}

// NewWithConfigTLS creates API client with TLS enabled.
// Deprecated: use New(addr, WithTLS(true), WithConfigPath(path)) instead.
func NewWithConfigTLS(baseURL string, configPath string) (*APIClient, error) {
	return New(baseURL, WithTLS(true), WithConfigPath(configPath))
}

func (c *APIClient) connect(addr string) error {
	var creds grpc.DialOption
	if c.TLS {
		creds = grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{}))
	} else {
		creds = grpc.WithTransportCredentials(insecure.NewCredentials())
	}

	// For development, use insecure credentials
	// In production, use TLS credentials
	opts := []grpc.DialOption{
		creds,
		grpc.WithUnaryInterceptor(c.authInterceptor()),
	}

	conn, err := grpc.NewClient(addr, opts...)
	if err != nil {
		return fmt.Errorf("grpc dial: %w", err)
	}

	c.conn = conn
	c.authSvc = v1.NewAuthServiceClient(conn)
	c.secretsSvc = v1.NewSecretsServiceClient(conn)
	c.syncSvc = v1.NewSyncServiceClient(conn)
	return nil
}

// LoadConfig loads configuration from file.
func (c *APIClient) LoadConfig() error {
	if c.configPath == "" {
		return nil
	}

	data, err := os.ReadFile(c.configPath)
	if err != nil {
		return err
	}

	// Parse JSON using standard decoder
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return err
	}
	c.config = cfg
	c.setAuthToken(cfg.AuthToken)
	return nil
}

// SaveConfig saves configuration to file.
func (c *APIClient) SaveConfig() error {
	if c.configPath == "" {
		return nil
	}

	c.config.BaseURL = c.BaseURL
	c.config.AuthToken = c.getAuthToken()

	dir := filepath.Dir(c.configPath)
	os.MkdirAll(dir, 0700)

	content, err := json.Marshal(map[string]any{
		"base_url":     c.BaseURL,
		"auth_token":   c.getAuthToken(),
		"last_sync_at": c.config.LastSyncAt,
	})
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	return os.WriteFile(c.configPath, content, 0600)
}

// Config returns a copy of the current config.
func (c *APIClient) Config() Config {
	return c.config
}

// SetLastSyncAt updates the LastSyncAt field and saves.
func (c *APIClient) SetLastSyncAt(t time.Time) {
	c.config.LastSyncAt = t.Format(time.RFC3339)
	c.SaveConfig()
}

// IsAuthenticated returns true if client has auth token.
func (c *APIClient) IsAuthenticated() bool {
	return c.getAuthToken() != ""
}

// ctxWithAuth creates context with JWT in metadata for gRPC calls.
// Token is added to context for backwards compatibility (tests) and
// to gRPC outgoing metadata via authInterceptor.
func (c *APIClient) ctxWithAuth(ctx context.Context) context.Context {
	if c.getAuthToken() == "" {
		return ctx
	}
	// For backwards compatibility with tests that check context.Value
	ctx = context.WithValue(ctx, authTokenKey{}, c.getAuthToken())
	// Token is added to gRPC metadata by authInterceptor
	return ctx
}

type authTokenKey struct{}

// getAuthToken returns current auth token (thread-safe).
func (c *APIClient) getAuthToken() string {
	c.authMu.RLock()
	defer c.authMu.RUnlock()
	return c.authToken
}

// setAuthToken updates auth token (thread-safe).
func (c *APIClient) setAuthToken(token string) {
	c.authMu.Lock()
	defer c.authMu.Unlock()
	c.authToken = token
}

// authInterceptor adds JWT token to outgoing gRPC metadata dynamically.
func (c *APIClient) authInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		token := c.getAuthToken()
		if token != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
		}
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// Register creates a new user account.
func (c *APIClient) Register(ctx context.Context, login, password string) (*model.UserResponse, error) {
	if c.authSvc == nil {
		return nil, fmt.Errorf("not connected")
	}

	resp, err := c.authSvc.Register(c.ctxWithAuth(ctx), &v1.RegisterRequest{
		Login:    login,
		Password: password,
	})
	if err != nil {
		return nil, err
	}

	// Save token
	c.setAuthToken(resp.Token)
	c.SaveConfig()

	id, err := parseUUID(resp.Id)
	if err != nil {
		return nil, fmt.Errorf("invalid user id: %w", err)
	}
	return &model.UserResponse{
		ID:        id,
		Login:     resp.Login,
		CreatedAt: resp.CreatedAt.AsTime(),
	}, nil
}

// Login authenticates a user.
func (c *APIClient) Login(ctx context.Context, login, password string) (*model.UserResponse, error) {
	if c.authSvc == nil {
		return nil, fmt.Errorf("not connected")
	}

	resp, err := c.authSvc.Login(c.ctxWithAuth(ctx), &v1.LoginRequest{
		Login:    login,
		Password: password,
	})
	if err != nil {
		return nil, err
	}

	// Save token
	c.setAuthToken(resp.Token)
	c.SaveConfig()

	id, err := parseUUID(resp.Id)
	if err != nil {
		return nil, fmt.Errorf("invalid user id: %w", err)
	}
	return &model.UserResponse{
		ID:        id,
		Login:     resp.Login,
		CreatedAt: resp.CreatedAt.AsTime(),
	}, nil
}

// Logout clears the auth token.
func (c *APIClient) Logout() {
	c.setAuthToken("")
	c.config.AuthToken = ""
	c.SaveConfig()
}

// LogoutAction sends logout request to server.
func (c *APIClient) LogoutAction(ctx context.Context) error {
	if c.authSvc == nil {
		return fmt.Errorf("not connected")
	}

	_, err := c.authSvc.Logout(c.ctxWithAuth(ctx), &emptypb.Empty{})
	c.Logout()
	return err
}

// ListSecrets returns all secrets for the current user.
func (c *APIClient) ListSecrets(ctx context.Context) ([]model.SecretResponse, error) {
	if c.secretsSvc == nil {
		return nil, fmt.Errorf("not connected")
	}

	resp, err := c.secretsSvc.ListSecrets(c.ctxWithAuth(ctx), &v1.ListSecretsRequest{})
	if err != nil {
		return nil, err
	}

	secrets := make([]model.SecretResponse, len(resp.Secrets))
	for i, s := range resp.Secrets {
		secrets[i] = secretFromProto(s)
	}
	return secrets, nil
}

// GetSecret returns a secret by ID.
func (c *APIClient) GetSecret(ctx context.Context, id uuid.UUID) (*model.SecretResponse, error) {
	if c.secretsSvc == nil {
		return nil, fmt.Errorf("not connected")
	}

	resp, err := c.secretsSvc.GetSecret(c.ctxWithAuth(ctx), &v1.GetSecretRequest{
		Id: id.String(),
	})
	if err != nil {
		return nil, err
	}

	secret := secretFromProto(resp.Secret)
	return &secret, nil
}

// CreateSecret creates a new secret.
func (c *APIClient) CreateSecret(ctx context.Context, secret model.SecretRequest) (*model.SecretResponse, error) {
	if c.secretsSvc == nil {
		return nil, fmt.Errorf("not connected")
	}

	resp, err := c.secretsSvc.CreateSecret(c.ctxWithAuth(ctx), &v1.CreateSecretRequest{
		Type:     secretTypeToProto(secret.Type),
		Metadata: secret.Metadata,
		Data:     secret.Data,
	})
	if err != nil {
		return nil, err
	}

	secretResp := secretFromProto(resp.Secret)
	return &secretResp, nil
}

// UpdateSecret updates an existing secret.
func (c *APIClient) UpdateSecret(ctx context.Context, id uuid.UUID, secret model.SecretRequest) (*model.SecretResponse, error) {
	if c.secretsSvc == nil {
		return nil, fmt.Errorf("not connected")
	}

	resp, err := c.secretsSvc.UpdateSecret(c.ctxWithAuth(ctx), &v1.UpdateSecretRequest{
		Id:       id.String(),
		Type:     secretTypeToProto(secret.Type),
		Metadata: secret.Metadata,
		Data:     secret.Data,
	})
	if err != nil {
		return nil, err
	}

	secretResp := secretFromProto(resp.Secret)
	return &secretResp, nil
}

// DeleteSecret deletes a secret by ID.
func (c *APIClient) DeleteSecret(ctx context.Context, id uuid.UUID) error {
	if c.secretsSvc == nil {
		return fmt.Errorf("not connected")
	}

	_, err := c.secretsSvc.DeleteSecret(c.ctxWithAuth(ctx), &v1.DeleteSecretRequest{
		Id: id.String(),
	})
	return err
}

// GetSync returns changes since the given time.
func (c *APIClient) GetSync(ctx context.Context, since time.Time) (*model.SyncResponse, error) {
	if c.syncSvc == nil {
		return nil, fmt.Errorf("not connected")
	}

	var sinceTs *timestamppb.Timestamp
	if !since.IsZero() {
		sinceTs = timestamppb.New(since)
	}

	resp, err := c.syncSvc.GetSync(c.ctxWithAuth(ctx), &v1.GetSyncRequest{
		Since: sinceTs,
	})
	if err != nil {
		return nil, err
	}

	updated := make([]model.SyncSecretResponse, len(resp.Updated))
	for i, s := range resp.Updated {
		id, _ := parseUUID(s.Id) // ignore parse error, UUID from valid gRPC response
		updated[i] = model.SyncSecretResponse{
			ID:       id,
			ClientID: s.ClientId,
			Type:     protoToSecretType(s.Type),
			Metadata: s.Metadata,
			Data:     s.Data,
		}
	}

	return &model.SyncResponse{
		Updated: updated,
		Deleted: resp.Deleted,
		SyncAt:  resp.SyncAt.AsTime(),
	}, nil
}

// PostSync sends batch changes to the server.
func (c *APIClient) PostSync(ctx context.Context, req model.SyncRequest) (*model.SyncResult, error) {
	if c.syncSvc == nil {
		return nil, fmt.Errorf("not connected")
	}

	secrets := make([]*v1.SyncSecret, len(req.Secrets))
	for i, s := range req.Secrets {
		secrets[i] = &v1.SyncSecret{
			ClientId: s.ClientID,
			Type:     secretTypeToProto(s.Type),
			Metadata: s.Metadata,
			Data:     s.Data,
		}
	}

	resp, err := c.syncSvc.PostSync(c.ctxWithAuth(ctx), &v1.PostSyncRequest{
		Secrets: secrets,
	})
	if err != nil {
		return nil, err
	}

	return &model.SyncResult{Synced: int(resp.Synced)}, nil
}

func secretFromProto(s *v1.Secret) model.SecretResponse {
	id, _ := parseUUID(s.Id) // ignore parse error, UUID from valid gRPC response
	return model.SecretResponse{
		ID:        id,
		ClientID:  s.ClientId,
		Type:      protoToSecretType(s.Type),
		Metadata:  s.Metadata,
		Data:      s.Data,
		CreatedAt: s.CreatedAt.AsTime(),
		UpdatedAt: s.UpdatedAt.AsTime(),
	}
}

func secretTypeToProto(t model.SecretType) v1.SecretType {
	switch t {
	case model.TypeLogin:
		return v1.SecretType_SECRET_TYPE_LOGIN
	case model.TypeNote:
		return v1.SecretType_SECRET_TYPE_NOTE
	case model.TypeCard:
		return v1.SecretType_SECRET_TYPE_CARD
	case model.TypeOTP:
		return v1.SecretType_SECRET_TYPE_OTP
	case model.TypeFile:
		return v1.SecretType_SECRET_TYPE_FILE
	default:
		return v1.SecretType_SECRET_TYPE_UNSPECIFIED
	}
}

func protoToSecretType(t v1.SecretType) model.SecretType {
	switch t {
	case v1.SecretType_SECRET_TYPE_LOGIN:
		return model.TypeLogin
	case v1.SecretType_SECRET_TYPE_NOTE:
		return model.TypeNote
	case v1.SecretType_SECRET_TYPE_CARD:
		return model.TypeCard
	case v1.SecretType_SECRET_TYPE_OTP:
		return model.TypeOTP
	case v1.SecretType_SECRET_TYPE_FILE:
		return model.TypeFile
	default:
		return model.TypeNote
	}
}

func parseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}
