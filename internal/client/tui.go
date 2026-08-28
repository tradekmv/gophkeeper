// Package client provides TUI implementation.
package client

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/tradekmv/gophkeeper.git/internal/client/presenter"
	"github.com/tradekmv/gophkeeper.git/internal/model"
)

// TUI provides interactive terminal UI
type TUI struct {
	api      *APIClient
	state    string
	prompter *presenter.TUIPrompter
	printer  presenter.Printer
}

// NewTUI creates a new TUI instance
func NewTUI(api *APIClient) *TUI {
	return &TUI{
		api:      api,
		state:    "auth",
		prompter: presenter.NewTUIPrompter(bufio.NewReader(os.Stdin)),
		printer:  presenter.NewTUIOutput(nil),
	}
}

// SetReader allows replacing the input reader (for testing)
func (t *TUI) SetReader(r *bufio.Reader) {
	t.prompter = presenter.NewTUIPrompter(r)
}

// Run starts the TUI loop
func (t *TUI) Run(ctx context.Context) error {
	for {
		switch t.state {
		case "auth":
			t.state = t.authMenu(ctx)
		case "list":
			t.state = t.listMenu(ctx)
		case "add":
			t.state = t.addMenu(ctx)
		case "quit":
			return nil
		}
	}
}

func (t *TUI) authMenu(ctx context.Context) string {
	if t.api.IsAuthenticated() {
		fmt.Println("\nYou are already logged in.")
		return "list"
	}

	fmt.Println("\n=== GophKeeper ===")
	fmt.Println("1. Register")
	fmt.Println("2. Login")
	fmt.Println("0. Quit")

	fmt.Print("Choice: ")
	input, _ := t.prompter.PromptField("")
	input = strings.TrimSpace(input)

	switch input {
	case "1":
		t.register(ctx)
		if t.api.IsAuthenticated() {
			return "list"
		}
	case "2":
		t.login(ctx)
		if t.api.IsAuthenticated() {
			return "list"
		}
	case "0":
		return "quit"
	}
	return "auth"
}

func (t *TUI) register(ctx context.Context) {
	login, _ := t.prompter.PromptField("Login")
	password, _ := t.prompter.PromptField("Password")

	resp, err := t.api.Register(ctx, login, password)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Registered: %s (token saved)\n", resp.Login)
}

func (t *TUI) login(ctx context.Context) {
	login, _ := t.prompter.PromptField("Login")
	password, _ := t.prompter.PromptField("Password")

	resp, err := t.api.Login(ctx, login, password)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Logged in: %s (token saved)\n", resp.Login)
}

func (t *TUI) listMenu(ctx context.Context) string {
	secrets, err := t.api.ListSecrets(ctx)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return t.authOrList(ctx)
	}

	fmt.Println("\n=== Secrets ===")
	t.printer.PrintSecrets(secrets)
	fmt.Println()
	fmt.Println("a. Add secret")
	fmt.Println("ls. List secrets")
	fmt.Println("s. Sync")
	fmt.Println("gs. Get sync")
	fmt.Println("ps. Post sync")
	fmt.Println("l. Logout")
	fmt.Println("0. Quit")

	fmt.Print("Choice: ")
	input, _ := t.prompter.PromptField("")
	input = strings.TrimSpace(input)

	switch input {
	case "a":
		return "add"
	case "s":
		t.sync(ctx)
		return "list"
	case "gs":
		t.getSyncMenu(ctx)
		return "list"
	case "ps":
		t.postSyncMenu(ctx)
		return "list"
	case "ls":
		return "list"
	case "l":
		t.api.Logout()
		return "auth"
	case "0":
		return "quit"
	case "d":
		if len(secrets) > 0 {
			fmt.Print("Enter number to delete: ")
			numStr, _ := t.prompter.PromptField("")
			if num, err := strconv.Atoi(numStr); err == nil && num >= 1 && num <= len(secrets) {
				t.deleteSecret(ctx, secrets[num-1].ID)
			}
		}
		return "list"
	case "e":
		if len(secrets) > 0 {
			fmt.Print("Enter number to edit: ")
			numStr, _ := t.prompter.PromptField("")
			if num, err := strconv.Atoi(numStr); err == nil && num >= 1 && num <= len(secrets) {
				t.editSecret(ctx, &secrets[num-1])
			}
		}
		return "list"
	default:
		if num, err := strconv.Atoi(input); err == nil && num >= 1 && num <= len(secrets) {
			t.viewSecret(ctx, secrets[num-1].ID)
		}
		return "list"
	}
}

func (t *TUI) authOrList(ctx context.Context) string {
	if !t.api.IsAuthenticated() {
		fmt.Println("Please login first.")
		return "auth"
	}
	return "list"
}

func (t *TUI) sync(ctx context.Context) {
	fmt.Println("Syncing...")

	var lastSync time.Time
	cfg := t.api.Config()
	if cfg.LastSyncAt != "" {
		if parsed, err := time.Parse(time.RFC3339, cfg.LastSyncAt); err == nil {
			lastSync = parsed
		}
	}

	resp, err := t.api.GetSync(ctx, lastSync)
	if err != nil {
		fmt.Printf("Sync error: %v\n", err)
		return
	}

	t.api.SetLastSyncAt(resp.SyncAt)
	fmt.Printf("Synced: %d updated, %d deleted\n", len(resp.Updated), len(resp.Deleted))
}

func (t *TUI) getSyncMenu(ctx context.Context) {
	sinceStr, _ := t.prompter.PromptField("Since (RFC3339, or Enter for all)")

	var since time.Time
	if sinceStr != "" {
		var err error
		since, err = time.Parse(time.RFC3339, sinceStr)
		if err != nil {
			fmt.Printf("Invalid date format: %v\n", err)
			return
		}
	}

	resp, err := t.api.GetSync(ctx, since)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("\nSync at: %s\n", resp.SyncAt)
	fmt.Printf("Updated: %d\n", len(resp.Updated))
	fmt.Printf("Deleted: %d\n", len(resp.Deleted))

	for _, s := range resp.Updated {
		fmt.Printf("  - [%s] %s\n", s.Type, s.Metadata)
	}
}

func (t *TUI) postSyncMenu(ctx context.Context) {
	fmt.Println("\n=== Post Sync ===")
	fmt.Println("This feature uploads local secrets to server.")

	secrets, err := t.api.ListSecrets(ctx)
	if err != nil {
		fmt.Printf("Error listing secrets: %v\n", err)
		return
	}

	if len(secrets) == 0 {
		fmt.Println("No secrets to sync")
		return
	}

	fmt.Printf("Found %d secrets\n", len(secrets))
	fmt.Print("Sync all? (y/n): ")
	confirm, _ := t.prompter.PromptField("")
	confirm = strings.TrimSpace(confirm)
	if confirm != "y" && confirm != "Y" {
		fmt.Println("Cancelled")
		return
	}

	syncSecrets := make([]model.SyncSecret, len(secrets))
	for i, s := range secrets {
		syncSecrets[i] = model.SyncSecret{
			ClientID: s.ClientID,
			Type:     s.Type,
			Metadata: s.Metadata,
			Data:     s.Data,
		}
	}

	result, err := t.api.PostSync(ctx, model.SyncRequest{Secrets: syncSecrets})
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Synced: %d secrets\n", result.Synced)
}

func (t *TUI) viewSecret(ctx context.Context, id [16]byte) {
	secret, err := t.api.GetSecret(ctx, id)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	t.printer.PrintSecret(secret)
}

func (t *TUI) deleteSecret(ctx context.Context, id [16]byte) {
	fmt.Print("Delete this secret? (y/n): ")
	confirm, _ := t.prompter.PromptField("")
	confirm = strings.TrimSpace(confirm)
	if confirm != "y" && confirm != "Y" {
		fmt.Println("Cancelled")
		return
	}

	err := t.api.DeleteSecret(ctx, id)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Println("Secret deleted")
}

func (t *TUI) editSecret(ctx context.Context, secret *model.SecretResponse) {
	fmt.Println("\n=== Edit Secret ===")
	fmt.Printf("Current metadata: %s\n", secret.Metadata)

	metadata, _ := t.prompter.PromptField("New metadata (or Enter to keep current)")
	if metadata == "" {
		metadata = secret.Metadata
	}

	data := t.prompter.PromptData(string(secret.Type))
	if data == "" {
		data = secret.Data
	}

	req := model.SecretRequest{
		Type:     secret.Type,
		Metadata: metadata,
		Data:     data,
	}

	updated, err := t.api.UpdateSecret(ctx, secret.ID, req)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Secret updated: %s\n", updated.ID)
}

func (t *TUI) addMenu(ctx context.Context) string {
	fmt.Println("\n=== Add Secret ===")
	fmt.Println("1. Login (website/account)")
	fmt.Println("2. Note (text)")
	fmt.Println("3. Card (credit card)")
	fmt.Println("4. OTP (2FA code)")
	fmt.Println("5. File (binary data)")
	fmt.Println("0. Back")

	fmt.Print("Type: ")
	input, _ := t.prompter.PromptField("")
	input = strings.TrimSpace(input)

	var secretType model.SecretType
	switch input {
	case "1":
		secretType = model.TypeLogin
	case "2":
		secretType = model.TypeNote
	case "3":
		secretType = model.TypeCard
	case "4":
		secretType = model.TypeOTP
	case "5":
		secretType = model.TypeFile
	case "0":
		return "list"
	default:
		fmt.Println("Invalid choice")
		return "add"
	}

	metadata, _ := t.prompter.PromptField("Metadata (description)")
	if metadata == "" {
		metadata = string(secretType)
	}

	data := t.prompter.PromptData(string(secretType))
	if data == "" {
		fmt.Println("Data is required")
		return "add"
	}

	req := model.SecretRequest{
		Type:     secretType,
		Metadata: metadata,
		Data:     data,
	}

	resp, err := t.api.CreateSecret(ctx, req)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return "add"
	}

	fmt.Printf("Created: %s\n", resp.ID)
	return "list"
}

// RunCLI is the entry point for TUI mode
func RunCLI(ctx context.Context, api *APIClient) {
	tui := NewTUI(api)
	if err := tui.Run(ctx); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}
