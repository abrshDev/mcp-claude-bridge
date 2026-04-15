// Command mcp-claude-bridge bridges an MCP stdio client (like
// Claude Desktop) to a remote MCP server speaking the SSE transport.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"os/signal"
	"syscall"

	"mcp-claude-bridge/internal/bridge"
	"mcp-claude-bridge/internal/config"
)

// version is set via -ldflags "-X main.version=..." at release time.
var version = "dev"

// binaryName is the program's identity as it shows up in logs and
// help text. Kept here (not in code spread across packages) so a fork
// can override it with a single ldflag:
//
//	go build -ldflags "-X main.binaryName=my-bridge"
var binaryName = "mcp-claude-bridge"

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	cfg, err := config.Parse(binaryName, args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	if cfg.ShowVersion {
		fmt.Fprintln(stdout, version)
		return 0
	}
	logger := log.New(stderr, "["+binaryName+"] ", log.LstdFlags|log.Lmicroseconds)
	logger.Printf("starting version=%s url=%s reconnect=%v", version, redactURL(cfg.URL), cfg.Reconnect)
	if cfg.InsecureSkipVerify {
		logger.Printf("WARNING: TLS certificate verification is disabled (--insecure-skip-verify). Do not use in production.")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		sig, ok := <-sigCh
		if !ok {
			return
		}
		logger.Printf("received signal %s, shutting down", sig)
		cancel()
	}()
	defer signal.Stop(sigCh)

	b := bridge.New(cfg, logger)
	if err := b.Run(ctx, stdin, stdout); err != nil {
		logger.Printf("bridge stopped: %v", err)
		return 1
	}
	logger.Printf("bridge stopped cleanly")
	return 0
}

// redactURL strips basic-auth credentials from a URL before logging.
// A URL with embedded userinfo (e.g. https://user:pass@host/path) would
// otherwise leak the password to stderr on startup. This does not
// redact query-string tokens — those are assumed to be configured
// intentionally and are left visible; if that matters for a given
// deployment, pass the token via --header instead.
func redactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.User == nil {
		return raw
	}
	u.User = url.User("REDACTED")
	return u.String()
}
