// Package tools registers the MCP tools exposed by tssh-mcp.
package tools

import (
	"tssh-mcp/internal/audit"
	"tssh-mcp/internal/policy"
	"tssh-mcp/internal/tssh"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Deps struct {
	Client *tssh.Client
	Policy *policy.Policy
	Audit  *audit.Logger
}

func Register(s *mcp.Server, d Deps) {
	registerHosts(s, d)
	registerExec(s, d)
	registerFile(s, d)
}

func boolPtr(v bool) *bool { return &v }
