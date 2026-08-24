// Package client provides tests for TUI.
package client

import (
	"bufio"
	"strings"
	"testing"

	"github.com/tradekmv/gophkeeper.git/internal/client/presenter"
)

func TestTUINew(t *testing.T) {
	api, _ := NewWithConfig("localhost:8080", "")
	tui := NewTUI(api)

	if tui == nil {
		t.Fatal("NewTUI() returned nil")
	}
	if tui.api != api {
		t.Error("API reference not set")
	}
	if tui.state != "auth" {
		t.Errorf("Initial state = %s", tui.state)
	}
}

func TestTUIPrompterField(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("test value\n"))
	prompter := presenter.NewTUIPrompter(reader)

	result, _ := prompter.PromptField("Label")
	if result != "test value" {
		t.Errorf("PromptField = %s", result)
	}
}

func TestTUIPrompterDataLogin(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("user\npass\nhttps://example.com\n"))
	prompter := presenter.NewTUIPrompter(reader)

	data := prompter.PromptData("login")
	if !strings.Contains(data, "user") {
		t.Errorf("Should contain login, got: %s", data)
	}
}

func TestTUIPrompterDataCard(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("1234567890123456\nJohn Doe\n12/25\n123\n"))
	prompter := presenter.NewTUIPrompter(reader)

	data := prompter.PromptData("card")
	if !strings.Contains(data, "1234567890123456") {
		t.Errorf("Should contain card number, got: %s", data)
	}
}

func TestTUIPrompterDataOTP(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("SECRET123\nGitHub\nuser@example.com\n"))
	prompter := presenter.NewTUIPrompter(reader)

	data := prompter.PromptData("otp")
	if !strings.Contains(data, "SECRET123") {
		t.Errorf("Should contain secret, got: %s", data)
	}
}
