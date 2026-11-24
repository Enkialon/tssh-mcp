// Package config loads the tssh-mcp runtime configuration from environment
// variables. Everything is optional; the defaults are usable as-is.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Mode controls which remote commands are allowed.
type Mode string

const (
	// ModeGuarded (default) blocks commands that match the destructive-command
	// denylist.
	ModeGuarded Mode = "guarded"
	// ModeReadOnly only allows a small set of read-only commands and refuses
	// shell operators.
	ModeReadOnly Mode = "readonly"
	// ModeFull performs no command-level checks. Host allowlisting and audit
	// logging still apply.
	ModeFull Mode = "full"
)

const (
	DefaultExecTimeout    = 60 * time.Second
	MaxExecTimeout        = 10 * time.Minute
	DefaultMaxOutputBytes = 256 * 1024
	MaxOutputBytes        = 4 * 1024 * 1024
	DefaultReadMaxBytes   = 256 * 1024
	MaxReadMaxBytes       = 4 * 1024 * 1024
	DefaultReadTimeout    = 60 * time.Second
)

type Config struct {
	// TSSHPath overrides the tssh executable (default: look up "tssh" in PATH).
	TSSHPath string
	// SSHConfigPath is the ssh config file that hosts are read from.
	SSHConfigPath string
	// AllowedHosts restricts which aliases/hostnames may be used. Empty means
	// every host found in SSHConfigPath is allowed; arbitrary destinations are
	// never accepted.
	AllowedHosts []string
	Mode         Mode
	// AllowDangerous disables the destructive-command denylist in guarded mode.
	AllowDangerous bool
	// ExtraArgs are appended to every tssh invocation (before the destination).
	ExtraArgs []string
	// AuditLogPath is the JSONL audit log. Empty disables auditing.
	AuditLogPath string
	Debug        bool
}

func Load() (*Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("locating home directory: %w", err)
	}

	cfg := &Config{
		TSSHPath:      strings.TrimSpace(os.Getenv("TSSH_MCP_TSSH_PATH")),
		SSHConfigPath: strings.TrimSpace(os.Getenv("TSSH_MCP_SSH_CONFIG")),
		Mode:          Mode(strings.ToLower(strings.TrimSpace(os.Getenv("TSSH_MCP_POLICY")))),
	}
	if cfg.SSHConfigPath == "" {
		cfg.SSHConfigPath = filepath.Join(home, ".ssh", "config")
	}
	if cfg.Mode == "" {
		cfg.Mode = ModeGuarded
	}
	switch cfg.Mode {
	case ModeGuarded, ModeReadOnly, ModeFull:
	default:
		return nil, fmt.Errorf("invalid TSSH_MCP_POLICY %q (want guarded, readonly or full)", cfg.Mode)
	}

	cfg.AllowDangerous = envBool("TSSH_MCP_ALLOW_DANGEROUS")
	cfg.Debug = envBool("TSSH_MCP_DEBUG")

	if raw := strings.TrimSpace(os.Getenv("TSSH_MCP_ALLOWED_HOSTS")); raw != "" {
		for _, p := range strings.Split(raw, ",") {
			if p = strings.TrimSpace(p); p != "" {
				cfg.AllowedHosts = append(cfg.AllowedHosts, p)
			}
		}
	}

	if raw := strings.TrimSpace(os.Getenv("TSSH_MCP_EXTRA_ARGS")); raw != "" {
		cfg.ExtraArgs = strings.Fields(raw)
	}

	switch strings.ToLower(strings.TrimSpace(os.Getenv("TSSH_MCP_AUDIT_LOG"))) {
	case "off", "none", "-", "false", "0":
		cfg.AuditLogPath = ""
	default:
		cfg.AuditLogPath = strings.TrimSpace(os.Getenv("TSSH_MCP_AUDIT_LOG"))
		if cfg.AuditLogPath == "" {
			if dir, err := os.UserConfigDir(); err == nil {
				cfg.AuditLogPath = filepath.Join(dir, "tssh-mcp", "audit.log")
			}
		}
	}

	return cfg, nil
}

func envBool(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}
