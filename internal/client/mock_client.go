//go:generate mockgen -destination=mock_auth_client.go -package=client github.com/tradekmv/gophkeeper.git/proto/api/v1 AuthServiceClient
//go:generate mockgen -destination=mock_secrets_client.go -package=client github.com/tradekmv/gophkeeper.git/proto/api/v1 SecretsServiceClient
//go:generate mockgen -destination=mock_sync_client.go -package=client github.com/tradekmv/gophkeeper.git/proto/api/v1 SyncServiceClient

// Package client provides mock implementations for gRPC clients.
package client
