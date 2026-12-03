// Command tssh-mcp is a stdio MCP server that exposes a local tssh
// installation to AI clients.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"tssh-mcp/internal/audit"
	"tssh-mcp/internal/config"
	"tssh-mcp/internal/policy"
	"tssh-mcp/internal/tools"
	"tssh-mcp/internal/tssh"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// version is overridden at build time with -ldflags "-X main.version=...".
var version = "1.0.0"

const instructions = `tssh-mcp runs commands on remote machines through the local tssh client.
- Call ssh_list_hosts first and use the returned aliases unchanged.
- ssh_exec runs a shell command and returns stdout, stderr and exit_code.
- ssh_read_file reads a UTF-8 text file (bounded by max_bytes).
- Destructive commands may be refused by server policy. Do not try to bypass the policy; ask the user to run the command manually.`

func main() {
	check := flag.Bool("check", false, "validate configuration, print diagnostics and exit")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("tssh-mcp " + version)
		return
	}

	cfg, err := config.Load()
	if err != nil {
		fail(err)
	}

	logger := newLogger(cfg.Debug)

	client, err := tssh.New(cfg)
	if err != nil {
		fail(err)
	}

	auditLog, err := audit.Open(cfg.AuditLogPath)
	if err != nil {
		logger.Warn("audit log disabled", "path", cfg.AuditLogPath, "error", err)
		auditLog = nil
	}
	if auditLog != nil {
		defer auditLog.Close()
	}

	if *check {
		runCheck(cfg, client, auditLog)
		return
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:        "tssh-mcp",
		Title:       "tssh SSH MCP",
		Description: "Run commands and read files on remote hosts through the local tssh client.",
		Version:     version,
	}, &mcp.ServerOptions{
		Instructions: instructions,
		Logger:       logger,
	})

	tools.Register(server, tools.Deps{
		Client: client,
		Policy: policy.New(cfg),
		Audit:  auditLog,
	})

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		fail(err)
	}
}

func newLogger(debug bool) *slog.Logger {
	level := slog.LevelWarn
	if debug {
		level = slog.LevelDebug
	}
	// Logs must go to stderr: stdout carries the MCP protocol.
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
}

func runCheck(cfg *config.Config, client *tssh.Client, auditLog *audit.Logger) {
	fmt.Printf("tssh-mcp %s\n", version)
	fmt.Printf("policy:     %s\n", cfg.Mode)
	fmt.Printf("tssh:       %s\n", client.TSSHPath())
	fmt.Printf("ssh config: %s\n", cfg.SSHConfigPath)
	if len(cfg.AllowedHosts) > 0 {
		fmt.Printf("allowlist:  %v\n", cfg.AllowedHosts)
	} else {
		fmt.Println("allowlist:  (all hosts in ssh config)")
	}
	if auditLog != nil {
		fmt.Printf("audit log:  %s\n", cfg.AuditLogPath)
	} else {
		fmt.Println("audit log:  disabled")
	}
	fmt.Println()

	res, err := client.ListHosts(true)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot read hosts: %v\n", err)
		os.Exit(2)
	}
	fmt.Printf("hosts (%d):\n", len(res.Hosts))
	for _, h := range res.Hosts {
		state := "allowed"
		if !h.Allowed {
			state = "blocked"
		}
		fmt.Printf("  [%s] %s", state, h.Name)
		if h.HostName != "" {
			fmt.Printf(" -> %s", h.HostName)
		}
		if h.User != "" {
			fmt.Printf(" user=%s", h.User)
		}
		if h.Port != 0 {
			fmt.Printf(" port=%d", h.Port)
		}
		fmt.Println()
	}
	for _, w := range res.Warnings {
		fmt.Fprintf(os.Stderr, "warning: %s\n", w)
	}
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "tssh-mcp: %v\n", err)
	os.Exit(1)
}
