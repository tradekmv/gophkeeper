// Package main provides tests for CLI client.
package main

import (
	"testing"

	"github.com/tradekmv/gophkeeper.git/internal/client"
	"github.com/tradekmv/gophkeeper.git/internal/client/presenter"
	"github.com/tradekmv/gophkeeper.git/internal/model"
)

func TestCLINew(t *testing.T) {
	apiClient, _ := client.NewWithConfig("http://localhost:8080", "")
	cli := &CLI{
		APIClient: apiClient,
		Presenter: presenter.NewCLIOutput(presenter.NullDevWriter()),
	}

	if cli.BaseURL != "http://localhost:8080" {
		t.Errorf("BaseURL = %s", cli.BaseURL)
	}
}

func TestPrintSecretsEmpty(t *testing.T) {
	p := presenter.NewCLIOutput(presenter.NullDevWriter())
	p.PrintSecrets([]model.SecretResponse{})
}

func TestPrintSecrets(t *testing.T) {
	p := presenter.NewCLIOutput(presenter.NullDevWriter())
	secrets := []model.SecretResponse{
		{ID: [16]byte{1}, Type: model.TypeLogin, Metadata: "test"},
	}
	p.PrintSecrets(secrets)
}

func TestPrintSecret(t *testing.T) {
	p := presenter.NewCLIOutput(presenter.NullDevWriter())
	secret := &model.SecretResponse{
		ID:       [16]byte{1},
		Type:     model.TypeLogin,
		Metadata: "test",
		Data:     `{"login":"user"}`,
	}
	p.PrintSecret(secret)
}

func TestParseUUID(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", "00000000-0000-0000-0000-000000000000"},
		{"00000000-0000-0000-0000-000000000001", "00000000-0000-0000-0000-000000000001"},
	}

	for _, tt := range tests {
		result := parseUUID(tt.input)
		if result.String() != tt.expected {
			t.Errorf("parseUUID(%s) = %s, want %s", tt.input, result.String(), tt.expected)
		}
	}
}
