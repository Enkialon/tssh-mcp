// Package tssh wraps the local tssh executable. tssh owns configuration,
// authentication and the SSH connection; this package only launches it,
// enforces the host allowlist and captures output.
package tssh

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"tssh-mcp/internal/config"
)

type Client struct {
	cfg      *config.Config
	tsshPath string

	mu       sync.Mutex
	hosts    []Host
	warnings []string
	hostsErr error
}

// New locates tssh and loads the host list.
func New(cfg *config.Config) (*Client, error) {
	tsshPath := cfg.TSSHPath
	if tsshPath != "" {
		if _, err := os.Stat(tsshPath); err != nil {
			return nil, fmt.Errorf("TSSH_MCP_TSSH_PATH %q is not usable: %w", tsshPath, err)
		}
	} else {
		found, err := exec.LookPath("tssh")
		if err != nil {
			found, err = exec.LookPath("tssh.exe")
		}
		if err != nil {
			return nil, errors.New("tssh executable not found in PATH; install tssh or set TSSH_MCP_TSSH_PATH")
		}
		tsshPath = found
	}

	c := &Client{cfg: cfg, tsshPath: tsshPath}
	c.reloadHosts()
	return c, nil
}

func (c *Client) TSSHPath() string { return c.tsshPath }

func (c *Client) Config() *config.Config { return c.cfg }

func (c *Client) reloadHosts() {
	hosts, warnings, err := parseSSHConfig(c.cfg.SSHConfigPath)
	c.mu.Lock()
	c.hosts, c.warnings, c.hostsErr = hosts, warnings, err
	c.mu.Unlock()
}

func (c *Client) snapshot() ([]Host, []string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]Host(nil), c.hosts...),
		append([]string(nil), c.warnings...),
		c.hostsErr
}

// ListHosts returns the hosts defined in ssh config, filtered by the
// allowlist unless includeBlocked is true.
func (c *Client) ListHosts(includeBlocked bool) (HostsResult, error) {
	c.reloadHosts()
	hosts, warnings, err := c.snapshot()
	if err != nil && len(hosts) == 0 {
		return HostsResult{}, fmt.Errorf("reading SSH config %s: %w", c.cfg.SSHConfigPath, err)
	}

	res := HostsResult{
		Hosts:      []Host{},
		Total:      len(hosts),
		Whitelist:  append([]string(nil), c.cfg.AllowedHosts...),
		ConfigFile: c.cfg.SSHConfigPath,
		Warnings:   warnings,
	}
	for _, h := range hosts {
		allowed := c.hostAllowed(h)
		h.Allowed = allowed
		if !allowed {
			res.FilteredOut++
			if !includeBlocked {
				continue
			}
		}
		res.Hosts = append(res.Hosts, h)
	}
	return res, nil
}

// ResolveHost validates an alias, enforces the allowlist, and returns the
// matching config entry. Arbitrary user@host destinations are rejected.
func (c *Client) ResolveHost(name string) (Host, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Host{}, errors.New("host is required; call ssh_list_hosts for valid aliases")
	}
	if len(name) > 200 || strings.ContainsAny(name, " \t\r\n\x00") {
		return Host{}, fmt.Errorf("invalid host %q: only aliases from ssh config are accepted", name)
	}

	c.reloadHosts()
	hosts, _, err := c.snapshot()
	if err != nil && len(hosts) == 0 {
		return Host{}, fmt.Errorf("reading SSH config %s: %w", c.cfg.SSHConfigPath, err)
	}

	var found *Host
	for i := range hosts {
		if hosts[i].Name == name {
			found = &hosts[i]
			break
		}
	}
	if found == nil {
		for i := range hosts {
			if strings.EqualFold(hosts[i].Name, name) {
				found = &hosts[i]
				break
			}
		}
	}
	if found == nil {
		return Host{}, fmt.Errorf("unknown host %q: not found in %s; call ssh_list_hosts for valid aliases", name, c.cfg.SSHConfigPath)
	}
	if !c.hostAllowed(*found) {
		return Host{}, fmt.Errorf("host %q is blocked by the allowlist (TSSH_MCP_ALLOWED_HOSTS)", found.Name)
	}
	return *found, nil
}

func (c *Client) hostAllowed(h Host) bool {
	patterns := c.cfg.AllowedHosts
	if len(patterns) == 0 {
		return true
	}
	for _, p := range patterns {
		if matchHostPattern(p, h.Name) || (h.HostName != "" && matchHostPattern(p, h.HostName)) {
			return true
		}
	}
	return false
}

func matchHostPattern(pattern, value string) bool {
	pattern = strings.ToLower(strings.TrimSpace(pattern))
	value = strings.ToLower(strings.TrimSpace(value))
	if pattern == "" || value == "" {
		return false
	}
	if pattern == value {
		return true
	}
	ok, err := path.Match(pattern, value)
	return err == nil && ok
}

type ExecOptions struct {
	Timeout        time.Duration
	MaxOutputBytes int
}

type ExecResult struct {
	ExitCode        int
	Stdout          string
	Stderr          string
	StdoutTruncated bool
	StderrTruncated bool
	TimedOut        bool
	Canceled        bool
	Duration        time.Duration
}

// Exec runs a command on the remote host through tssh. A non-zero remote exit
// code is reported in the result, not as a Go error.
func (c *Client) Exec(ctx context.Context, host Host, command string, opt ExecOptions) (ExecResult, error) {
	if strings.TrimSpace(command) == "" {
		return ExecResult{}, errors.New("command is required")
	}
	if strings.ContainsRune(command, 0) {
		return ExecResult{}, errors.New("command contains a NUL byte")
	}
	if len(command) > 100_000 {
		return ExecResult{}, errors.New("command is too long (limit 100000 bytes)")
	}

	timeout := opt.Timeout
	if timeout <= 0 {
		timeout = config.DefaultExecTimeout
	}
	maxOut := opt.MaxOutputBytes
	if maxOut <= 0 {
		maxOut = config.DefaultMaxOutputBytes
	}

	// -T: no pseudo-terminal (binary-clean output).
	// -n: never read from stdin, so tssh cannot consume the MCP stream.
	args := make([]string, 0, 4+len(c.cfg.ExtraArgs))
	args = append(args, "-T", "-n")
	args = append(args, c.cfg.ExtraArgs...)
	args = append(args, host.Name, command)

	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, c.tsshPath, args...)
	cmd.WaitDelay = 2 * time.Second
	stdout := newLimitedBuffer(maxOut)
	stderr := newLimitedBuffer(maxOut)
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	start := time.Now()
	err := cmd.Run()
	res := ExecResult{
		Stdout:          stdout.String(),
		Stderr:          stderr.String(),
		StdoutTruncated: stdout.Truncated(),
		StderrTruncated: stderr.Truncated(),
		Duration:        time.Since(start),
	}

	if err != nil {
		var exitErr *exec.ExitError
		switch {
		case errors.Is(runCtx.Err(), context.DeadlineExceeded):
			res.TimedOut = true
			res.ExitCode = -1
		case errors.Is(runCtx.Err(), context.Canceled):
			res.Canceled = true
			res.ExitCode = -1
		case errors.As(err, &exitErr):
			res.ExitCode = exitErr.ExitCode()
		default:
			return res, fmt.Errorf("starting tssh: %w", err)
		}
	}
	return res, nil
}

type FileResult struct {
	Path      string
	Content   string
	Bytes     int
	Truncated bool
}

// ReadFile reads a UTF-8 text file from the remote host. Reading is bounded
// on the remote side (head -c), so huge files are not pulled over the wire.
func (c *Client) ReadFile(ctx context.Context, host Host, filePath string, maxBytes int) (FileResult, error) {
	filePath = strings.TrimSpace(filePath)
	if filePath == "" {
		return FileResult{}, errors.New("path is required")
	}
	if strings.ContainsRune(filePath, 0) {
		return FileResult{}, errors.New("path contains a NUL byte")
	}
	if len(filePath) > 4096 {
		return FileResult{}, errors.New("path is too long")
	}
	if maxBytes <= 0 {
		maxBytes = config.DefaultReadMaxBytes
	}
	if maxBytes > config.MaxReadMaxBytes {
		maxBytes = config.MaxReadMaxBytes
	}

	// head -c bounds the transfer; '+1' lets us detect truncation.
	remoteCmd := "head -c " + strconv.Itoa(maxBytes+1) + " -- " + shellQuote(filePath)
	res, err := c.Exec(ctx, host, remoteCmd, ExecOptions{
		Timeout:        config.DefaultReadTimeout,
		MaxOutputBytes: maxBytes + 1,
	})
	if err != nil {
		return FileResult{}, err
	}
	if res.TimedOut {
		return FileResult{}, fmt.Errorf("reading %s timed out after %s", filePath, config.DefaultReadTimeout)
	}
	if res.Canceled {
		return FileResult{}, errors.New("read canceled")
	}
	if res.ExitCode != 0 {
		msg := strings.TrimSpace(res.Stderr)
		if msg == "" {
			msg = "no error output"
		}
		return FileResult{}, fmt.Errorf("reading %s failed (exit code %d): %s", filePath, res.ExitCode, msg)
	}

	data := []byte(res.Stdout)
	truncated := false
	if len(data) > maxBytes {
		data = data[:maxBytes]
		truncated = true
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return FileResult{}, fmt.Errorf("%s appears to be binary (contains NUL bytes); use ssh_exec with base64 if needed", filePath)
	}
	if !utf8.Valid(data) {
		return FileResult{}, fmt.Errorf("%s is not valid UTF-8 text; use ssh_exec with base64 if needed", filePath)
	}

	return FileResult{
		Path:      filePath,
		Content:   string(data),
		Bytes:     len(data),
		Truncated: truncated,
	}, nil
}

// shellQuote quotes a string for a POSIX remote shell.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// limitedBuffer keeps at most limit bytes while reporting the full length to
// the writer.
type limitedBuffer struct {
	mu    sync.Mutex
	buf   bytes.Buffer
	limit int
	total int64
}

func newLimitedBuffer(limit int) *limitedBuffer {
	return &limitedBuffer{limit: limit}
}

func (w *limitedBuffer) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.total += int64(len(p))
	if remaining := w.limit - w.buf.Len(); remaining > 0 {
		if len(p) > remaining {
			w.buf.Write(p[:remaining])
		} else {
			w.buf.Write(p)
		}
	}
	return len(p), nil
}

func (w *limitedBuffer) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.String()
}

func (w *limitedBuffer) Truncated() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.total > int64(w.limit)
}
