package tools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"tssh-mcp/internal/audit"
	"tssh-mcp/internal/config"
	"tssh-mcp/internal/tssh"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type execInput struct {
	Host           string `json:"host" jsonschema:"SSH host alias exactly as returned by ssh_list_hosts"`
	Command        string `json:"command" jsonschema:"shell command line to run on the remote host"`
	TimeoutSeconds int    `json:"timeout_seconds,omitempty" jsonschema:"command timeout in seconds (default 60, max 600)"`
	MaxOutputBytes int    `json:"max_output_bytes,omitempty" jsonschema:"capture limit per output stream in bytes (default 262144, max 4194304)"`
}

type execOutput struct {
	Host       string `json:"host"`
	Command    string `json:"command"`
	ExitCode   int    `json:"exit_code"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	TimedOut   bool   `json:"timed_out"`
	Canceled   bool   `json:"canceled"`
	Truncated  bool   `json:"truncated"`
	DurationMS int64  `json:"duration_ms"`
}

func registerExec(s *mcp.Server, d Deps) {
	mcp.AddTool(s, &mcp.Tool{
		Name:  "ssh_exec",
		Title: "Execute remote command",
		Description: "Run a shell command on a remote host through the local tssh client and return stdout, stderr and exit_code. " +
			"The host must be an alias returned by ssh_list_hosts. Destructive commands are refused by server policy; ask the user to run those manually instead of trying to bypass the policy.",
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:    false,
			IdempotentHint:  false,
			DestructiveHint: boolPtr(true),
			OpenWorldHint:   boolPtr(true),
		},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in execInput) (*mcp.CallToolResult, execOutput, error) {
		if strings.TrimSpace(in.Command) == "" {
			return nil, execOutput{}, fmt.Errorf("command is required")
		}

		host, err := d.Client.ResolveHost(in.Host)
		if err != nil {
			d.Audit.Log(auditEvent("ssh_exec", in.Host, in.Command, "error", err))
			return nil, execOutput{}, err
		}

		decision := d.Policy.CheckCommand(in.Command)
		if !decision.Allowed {
			err := fmt.Errorf("refused by tssh-mcp policy (%s): %s; ask the user to run this command manually", decision.Rule, decision.Reason)
			d.Audit.Log(audit.Event{
				Tool:     "ssh_exec",
				Host:     host.Name,
				Action:   in.Command,
				Decision: "denied",
				Rule:     decision.Rule,
				Error:    decision.Reason,
			})
			return nil, execOutput{}, err
		}

		timeout := clampInt(in.TimeoutSeconds, 1, int(config.MaxExecTimeout.Seconds()), int(config.DefaultExecTimeout.Seconds()))
		maxOut := clampInt(in.MaxOutputBytes, 1024, config.MaxOutputBytes, config.DefaultMaxOutputBytes)

		res, err := d.Client.Exec(ctx, host, in.Command, tssh.ExecOptions{
			Timeout:        time.Duration(timeout) * time.Second,
			MaxOutputBytes: maxOut,
		})
		if err != nil {
			d.Audit.Log(auditEvent("ssh_exec", host.Name, in.Command, "error", err))
			return nil, execOutput{}, err
		}

		exitCode := res.ExitCode
		durationMS := res.Duration.Milliseconds()
		d.Audit.Log(audit.Event{
			Tool:       "ssh_exec",
			Host:       host.Name,
			Action:     in.Command,
			Decision:   "allowed",
			ExitCode:   &exitCode,
			DurationMS: &durationMS,
		})

		out := execOutput{
			Host:       host.Name,
			Command:    in.Command,
			ExitCode:   res.ExitCode,
			Stdout:     res.Stdout,
			Stderr:     res.Stderr,
			TimedOut:   res.TimedOut,
			Canceled:   res.Canceled,
			Truncated:  res.StdoutTruncated || res.StderrTruncated,
			DurationMS: durationMS,
		}
		result := &mcp.CallToolResult{
			IsError: out.TimedOut || out.Canceled || out.ExitCode != 0,
			Content: []mcp.Content{&mcp.TextContent{Text: formatExec(out, timeout)}},
		}
		return result, out, nil
	})
}

func formatExec(out execOutput, timeoutSeconds int) string {
	var b strings.Builder
	switch {
	case out.TimedOut:
		fmt.Fprintf(&b, "TIMEOUT after %ds (exit_code=-1); partial output follows\n", timeoutSeconds)
	case out.Canceled:
		b.WriteString("CANCELED by the MCP client\n")
	default:
		fmt.Fprintf(&b, "exit_code=%d\n", out.ExitCode)
	}
	fmt.Fprintf(&b, "host=%s duration_ms=%d\n", out.Host, out.DurationMS)

	b.WriteString("--- stdout ---\n")
	if out.Stdout == "" {
		b.WriteString("(empty)\n")
	} else {
		b.WriteString(out.Stdout)
		if !strings.HasSuffix(out.Stdout, "\n") {
			b.WriteString("\n")
		}
	}
	b.WriteString("--- stderr ---\n")
	if out.Stderr == "" {
		b.WriteString("(empty)\n")
	} else {
		b.WriteString(out.Stderr)
		if !strings.HasSuffix(out.Stderr, "\n") {
			b.WriteString("\n")
		}
	}
	if out.Truncated {
		b.WriteString("[output truncated by max_output_bytes]\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func clampInt(v, min, max, def int) int {
	if v <= 0 {
		v = def
	}
	if v < min {
		v = min
	}
	if v > max {
		v = max
	}
	return v
}

func auditEvent(tool, host, action, decision string, err error) audit.Event {
	e := audit.Event{Tool: tool, Host: host, Action: action, Decision: decision}
	if err != nil {
		e.Error = err.Error()
	}
	return e
}
