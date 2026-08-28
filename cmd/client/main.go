// Package main is the entry point for GophKeeper CLI client.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/pflag"

	"github.com/tradekmv/gophkeeper.git/internal/client"
	"github.com/tradekmv/gophkeeper.git/internal/client/presenter"
	"github.com/tradekmv/gophkeeper.git/internal/model"
	"github.com/tradekmv/gophkeeper.git/pkg/logger"
)

var (
	buildVersion = "N/A"
	buildDate    = "N/A"
	buildCommit  = "N/A"
)

// CLI wraps APIClient with CLI-specific helpers
type CLI struct {
	*client.APIClient
	Log       *logger.Logger
	Presenter presenter.Printer
}

func main() {
	fmt.Printf("GophKeeper CLI v%s (%s)\n\n", buildVersion, buildDate)

	fs := pflag.NewFlagSet("gophkeeper", pflag.ContinueOnError)

	serverAddr := fs.String("server", "localhost:9090", "gRPC server address (host:port)")
	tls := fs.Bool("tls", false, "use TLS connection")
	login := fs.String("login", "", "login")
	password := fs.String("password", "", "password")
	action := fs.String("action", "", "action: register, login, list, get, add, delete, update, sync, get-sync, post-sync, logout")
	secretType := fs.String("type", "note", "secret type: login, note, card, file, otp")
	id := fs.String("id", "", "secret ID")
	metadata := fs.String("metadata", "", "secret metadata")
	data := fs.String("data", "", "secret data (JSON string)")
	showVersion := fs.Bool("version", false, "show version")

	fs.Parse(os.Args[1:])

	if *showVersion {
		fmt.Printf("Version: %s\nBuild: %s\nCommit: %s\n", buildVersion, buildDate, buildCommit)
		return
	}

	log := logger.New("info")

	var apiClient *client.APIClient
	var err error
	if *tls {
		apiClient, err = client.NewWithConfigTLS(*serverAddr, "")
	} else {
		apiClient, err = client.NewWithConfig(*serverAddr, "")
	}
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create client")
	}

	cli := &CLI{
		APIClient: apiClient,
		Log:       log,
		Presenter: presenter.NewCLIOutput(nil),
	}

	ctx := context.Background()

	switch *action {
	case "register":
		if *login == "" || *password == "" {
			fmt.Println("Error: --login and --password required")
			return
		}
		user, err := cli.Register(ctx, *login, *password)
		if err != nil {
			log.Errorf("register failed: %v", err)
			return
		}
		fmt.Printf("Registered: %s\n", user.Login)

	case "login":
		if *login == "" || *password == "" {
			fmt.Println("Error: --login and --password required")
			return
		}
		user, err := cli.Login(ctx, *login, *password)
		if err != nil {
			log.Errorf("login failed: %v", err)
			return
		}
		fmt.Printf("Logged in: %s\n", user.Login)

	case "logout":
		if err := cli.LogoutAction(ctx); err != nil {
			log.Errorf("logout failed: %v", err)
			return
		}
		fmt.Println("Logged out")

	case "list":
		secrets, err := cli.ListSecrets(ctx)
		if err != nil {
			log.Errorf("list failed: %v", err)
			return
		}
		cli.Presenter.PrintSecrets(secrets)

	case "get":
		if *id == "" {
			fmt.Println("Error: --id required")
			return
		}
		secret, err := cli.GetSecret(ctx, parseUUID(*id))
		if err != nil {
			log.Errorf("get failed: %v", err)
			return
		}
		cli.Presenter.PrintSecret(secret)

	case "add":
		req := model.SecretRequest{
			Type:     model.SecretType(*secretType),
			Metadata: *metadata,
			Data:     *data,
		}
		if *metadata == "" {
			req.Metadata = "CLI secret"
		}
		if *data == "" {
			req.Data = presenter.PromptData(*secretType, nil)
		}
		result, err := cli.CreateSecret(ctx, req)
		if err != nil {
			log.Errorf("create failed: %v", err)
			return
		}
		fmt.Printf("Secret created: %s\n", result.ID)

	case "update":
		if *id == "" {
			fmt.Println("Error: --id required for update")
			return
		}
		req := model.SecretRequest{
			Type:     model.SecretType(*secretType),
			Metadata: *metadata,
			Data:     *data,
		}
		if *metadata == "" {
			req.Metadata = "Updated secret"
		}
		result, err := cli.UpdateSecret(ctx, parseUUID(*id), req)
		if err != nil {
			log.Errorf("update failed: %v", err)
			return
		}
		fmt.Printf("Secret updated: %s\n", result.ID)

	case "delete":
		if *id == "" {
			fmt.Println("Error: --id required")
			return
		}
		if err := cli.DeleteSecret(ctx, parseUUID(*id)); err != nil {
			log.Errorf("delete failed: %v", err)
			return
		}
		fmt.Println("Secret deleted")

	case "sync":
		var since time.Time
		cfg := cli.Config()
		if cfg.LastSyncAt != "" {
			since, _ = time.Parse(time.RFC3339, cfg.LastSyncAt)
		}
		resp, err := cli.GetSync(ctx, since)
		if err != nil {
			log.Errorf("sync failed: %v", err)
			return
		}
		cli.SetLastSyncAt(resp.SyncAt)
		fmt.Printf("Synced: %d updated, %d deleted\n", len(resp.Updated), len(resp.Deleted))

	case "get-sync":
		sinceStr := ""
		if len(os.Args) > 2 {
			sinceStr = os.Args[2]
		}
		var since time.Time
		if sinceStr != "" {
			since, _ = time.Parse(time.RFC3339, sinceStr)
		}
		resp, err := cli.GetSync(ctx, since)
		if err != nil {
			log.Errorf("get-sync failed: %v", err)
			return
		}
		fmt.Printf("Sync at: %s\n", resp.SyncAt)
		fmt.Printf("Updated: %d\n", len(resp.Updated))
		fmt.Printf("Deleted: %d\n", len(resp.Deleted))

	case "post-sync":
		var req model.SyncRequest
		if err := json.NewDecoder(os.Stdin).Decode(&req); err != nil {
			log.Errorf("post-sync failed: %v", err)
			return
		}
		resp, err := cli.PostSync(ctx, req)
		if err != nil {
			log.Errorf("post-sync failed: %v", err)
			return
		}
		fmt.Printf("Synced: %d\n", resp.Synced)
		fmt.Printf("Sync at: %s\n", resp.SyncAt)

	default:
		fmt.Println("GophKeeper CLI - Password Manager")
		fmt.Println()
		fmt.Println("Usage:")
		fmt.Println("  gophkeeper --action register --login user --password pass")
		fmt.Println("  gophkeeper --action login --login user --password pass")
		fmt.Println("  gophkeeper --action logout")
		fmt.Println("  gophkeeper --action list")
		fmt.Println("  gophkeeper --action get --id UUID")
		fmt.Println("  gophkeeper --action add --type login --data '{\"login\":\"user\",\"password\":\"pass\"}'")
		fmt.Println("  gophkeeper --action update --id UUID --type login --data '...'")
		fmt.Println("  gophkeeper --action delete --id UUID")
		fmt.Println("  gophkeeper --action sync")
		fmt.Println("  gophkeeper --action get-sync [RFC3339 timestamp]")
		fmt.Println("  gophkeeper --action post-sync < secrets.json")
	}
}

func parseUUID(s string) uuid.UUID {
	if s == "" {
		return uuid.Nil
	}
	u, _ := uuid.Parse(s)
	return u
}
