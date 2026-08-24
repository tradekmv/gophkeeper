// Package main is the entry point for GophKeeper TUI client.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/pflag"

	"github.com/tradekmv/gophkeeper.git/internal/client"
)

var (
	buildVersion = "dev"
	buildDate    = "N/A"
	buildCommit  = "N/A"
)

func main() {
	fs := pflag.NewFlagSet("gophkeeper-tui", pflag.ContinueOnError)

	serverAddr := fs.String("server", "localhost:9090", "gRPC server address (host:port)")
	tls := fs.Bool("tls", false, "use TLS connection")
	showVersion := fs.Bool("version", false, "show version")

	fs.Parse(os.Args[1:])

	if *showVersion {
		fmt.Printf("GophKeeper TUI v%s (%s)\nBuild: %s\n", buildVersion, buildDate, buildCommit)
		return
	}

	var api *client.APIClient
	var err error
	if *tls {
		api, err = client.NewWithConfigTLS(*serverAddr, "")
	} else {
		api, err = client.NewWithConfig(*serverAddr, "")
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()
	client.RunCLI(ctx, api)
}
