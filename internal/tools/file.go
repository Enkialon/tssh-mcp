package tools

import (
	"context"
	"fmt"
	"strings"

	"tssh-mcp/internal/config"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type readFileInput struct {
	Host     string `json:"host" jsonschema:"SSH host alias exactly as returned by ssh_list_hosts"`
	Path     string `json:"path" jsonschema:"absolute path of the UTF-8 text file on the remote host"`
	MaxBytes int    `json:"max_bytes,omitempty" jsonschema:"maximum bytes to return (default 262144, max 4194304)"`
}

type readFileOutput struct {
	Host      string `json:"host"`
	Path      string `json:"path"`
	Content   string `json:"content"`
	Bytes     int    `json:"bytes"`
	Truncated bool   `json:"truncated"`
}

func registerFile(s *mcp.Server, d Deps) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "ssh_read_file",
		Title:       "Read remote file",
		Description: "Read a UTF-8 text file from a remote host through the local tssh client. Binary files are refused; use ssh_exec with base64 for those. Large files are truncated at max_bytes.",
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:    true,
			IdempotentHint:  true,
			DestructiveHint: boolPtr(false),
			OpenWorldHint:   boolPtr(true),
		},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in readFileInput) (*mcp.CallToolResult, readFileOutput, error) {
		if strings.TrimSpace(in.Path) == "" {
			return nil, readFileOutput{}, fmt.Errorf("path is required")
		}

		host, err := d.Client.ResolveHost(in.Host)
		if err != nil {
			d.Audit.Log(auditEvent("ssh_read_file", in.Host, in.Path, "error", err))
			return nil, readFileOutput{}, err
		}

		maxBytes := clampInt(in.MaxBytes, 1, config.MaxReadMaxBytes, config.DefaultReadMaxBytes)
		res, err := d.Client.ReadFile(ctx, host, in.Path, maxBytes)
		if err != nil {
			d.Audit.Log(auditEvent("ssh_read_file", host.Name, in.Path, "error", err))
			return nil, readFileOutput{}, err
		}
		d.Audit.Log(auditEvent("ssh_read_file", host.Name, in.Path, "allowed", nil))

		out := readFileOutput{
			Host:      host.Name,
			Path:      res.Path,
			Content:   res.Content,
			Bytes:     res.Bytes,
			Truncated: res.Truncated,
		}

		text := res.Content
		if text == "" {
			text = "(empty file)"
		}
		if res.Truncated {
			text += fmt.Sprintf("\n[truncated at %d bytes; raise max_bytes to read more]", maxBytes)
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: text}},
		}, out, nil
	})
}
