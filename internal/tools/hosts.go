package tools

import (
	"context"
	"fmt"
	"strings"

	"tssh-mcp/internal/tssh"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type listHostsInput struct {
	IncludeBlocked bool `json:"include_blocked,omitempty" jsonschema:"also list hosts blocked by the allowlist (marked allowed=false)"`
}

func registerHosts(s *mcp.Server, d Deps) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "ssh_list_hosts",
		Title:       "List SSH hosts",
		Description: "List the SSH host aliases from the local ssh config (~/.ssh/config) that this server is allowed to use. Call this before ssh_exec or ssh_read_file and pass the returned alias unchanged.",
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:    true,
			IdempotentHint:  true,
			DestructiveHint: boolPtr(false),
			OpenWorldHint:   boolPtr(false),
		},
	}, func(_ context.Context, _ *mcp.CallToolRequest, in listHostsInput) (*mcp.CallToolResult, tssh.HostsResult, error) {
		res, err := d.Client.ListHosts(in.IncludeBlocked)
		if err != nil {
			d.Audit.Log(auditEvent("ssh_list_hosts", "", "", "error", err))
			return nil, tssh.HostsResult{}, err
		}
		d.Audit.Log(auditEvent("ssh_list_hosts", "", "", "allowed", nil))
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: formatHosts(res)}},
		}, res, nil
	})
}

func formatHosts(res tssh.HostsResult) string {
	var b strings.Builder
	if len(res.Whitelist) > 0 {
		fmt.Fprintf(&b, "%d connectable host(s) (allowlist: %s):\n", len(res.Hosts), strings.Join(res.Whitelist, ", "))
	} else {
		fmt.Fprintf(&b, "%d connectable host(s) from %s:\n", len(res.Hosts), res.ConfigFile)
	}
	if res.FilteredOut > 0 {
		fmt.Fprintf(&b, "(%d host(s) hidden by the allowlist)\n", res.FilteredOut)
	}
	if len(res.Hosts) == 0 {
		b.WriteString("No usable hosts. Add a Host entry to the ssh config, or loosen TSSH_MCP_ALLOWED_HOSTS.\n")
	}
	for _, h := range res.Hosts {
		b.WriteString("- ")
		b.WriteString(h.Name)
		if h.HostName != "" {
			b.WriteString(" -> ")
			b.WriteString(h.HostName)
		}
		if h.User != "" {
			b.WriteString(" user=")
			b.WriteString(h.User)
		}
		if h.Port != 0 {
			fmt.Fprintf(&b, " port=%d", h.Port)
		}
		if !h.Allowed {
			b.WriteString(" [blocked]")
		}
		b.WriteString("\n")
	}
	for _, w := range res.Warnings {
		b.WriteString("warning: ")
		b.WriteString(w)
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
