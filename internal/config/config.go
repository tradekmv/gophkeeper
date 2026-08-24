// Package config provides application configuration via flags and environment variables.
package config

import (
	"flag"
	"log"
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration.
type Config struct {
	ServerAddress   string
	DatabaseURI     string
	AuthSecretKey   string
	EncryptionKey   string
	RunEnv          string
	BaseURL         string
	ServerTimeout   time.Duration
	ShutdownTimeout time.Duration

	// gRPC settings
	EnableGRPC           bool
	GRPCAddress          string
	EnableGRPCReflection bool

	// TLS settings
	TLSCert string
	TLSKey  string
	TLSCA   string
}

// Load parses flags and environment variables.
func Load() *Config {
	var (
		addr     = flag.String("a", ":8080", "server address")
		dbURI    = flag.String("d", "", "database URI (env DATABASE_URI)")
		secret   = flag.String("s", "", "auth secret key (env AUTH_SECRET_KEY)")
		env      = flag.String("e", "dev", "run environment")
		baseURL  = flag.String("u", "http://localhost:8080", "base URL")
		timeout  = flag.Int("t", 10, "server timeout (seconds)")
		shutdown = flag.Int("w", 30, "shutdown timeout (seconds)")

		// gRPC
		enableGRPC        = flag.Bool("grpc", false, "enable gRPC server")
		grpcAddr          = flag.String("grpc-addr", ":9090", "gRPC server address")
		enableGRPCReflect = flag.Bool("grpc-reflection", false, "enable gRPC reflection")

		// TLS
		tlsCert = flag.String("tls-cert", "", "TLS certificate file")
		tlsKey  = flag.String("tls-key", "", "TLS key file")
		tlsCA   = flag.String("tls-ca", "", "TLS CA file (for mTLS)")
	)

	flag.Parse()

	return &Config{
		ServerAddress:   envOrDefault("SERVER_ADDRESS", *addr),
		DatabaseURI:     envOrDefault("DATABASE_URI", *dbURI),
		AuthSecretKey:   envOrDefault("AUTH_SECRET_KEY", *secret),
		EncryptionKey:   envOrDefault("ENCRYPTION_KEY", ""),
		RunEnv:          envOrDefault("RUN_ENV", *env),
		BaseURL:         envOrDefault("BASE_URL", *baseURL),
		ServerTimeout:   time.Duration(envOrInt("SERVER_TIMEOUT", *timeout)) * time.Second,
		ShutdownTimeout: time.Duration(envOrInt("SHUTDOWN_TIMEOUT", *shutdown)) * time.Second,

		EnableGRPC:           envOrBool("ENABLE_GRPC", *enableGRPC),
		GRPCAddress:          envOrDefault("GRPC_ADDRESS", *grpcAddr),
		EnableGRPCReflection: envOrBool("ENABLE_GRPC_REFLECTION", *enableGRPCReflect),

		TLSCert: envOrDefault("TLS_CERT", *tlsCert),
		TLSKey:  envOrDefault("TLS_KEY", *tlsKey),
		TLSCA:   envOrDefault("TLS_CA", *tlsCA),
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envOrInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func envOrBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		return v == "true" || v == "1" || v == "yes"
	}
	return fallback
}

// IsProduction returns true if RunEnv is "prod".
func (c *Config) IsProduction() bool {
	return c.RunEnv == "prod"
}

// Validate checks required fields.
func (c *Config) Validate() error {
	if c.DatabaseURI == "" {
		return errDatabaseRequired
	}
	if c.AuthSecretKey == "" {
		return errSecretRequired
	}
	if c.EncryptionKey != "" && len(c.EncryptionKey) < 32 {
		return errEncryptionKeyTooShort
	}
	if c.RunEnv == "prod" && c.EncryptionKey == "" {
		return errEncryptionKeyRequired
	}
	if c.EncryptionKey == "" {
		log.Printf("[WARNING] EncryptionKey not set — data stored unencrypted in database")
	}
	return nil
}

var (
	errDatabaseRequired      = &ConfigError{Field: "DatabaseURI", Msg: "required"}
	errSecretRequired        = &ConfigError{Field: "AuthSecretKey", Msg: "required"}
	errEncryptionKeyTooShort = &ConfigError{Field: "EncryptionKey", Msg: "must be at least 32 bytes"}
	errEncryptionKeyRequired = &ConfigError{Field: "EncryptionKey", Msg: "required in production"}
)

// ConfigError represents a configuration validation error.
type ConfigError struct {
	Field string
	Msg   string
}

func (e *ConfigError) Error() string {
	return e.Field + ": " + e.Msg
}
