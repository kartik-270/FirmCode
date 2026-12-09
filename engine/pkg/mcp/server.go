// Package mcp implements the Model Context Protocol server for AI coding agents.
package mcp

import "context"

// ToolNames lists the MCP tools exposed to coding agents.
var ToolNames = []string{
	"scan_changes",
	"explain_finding",
	"apply_fix",
	"get_policy",
}

// Server serves Guardline MCP tools over stdio.
type Server struct{}

// NewServer creates a new Guardline MCP server instance.
func NewServer() *Server {
	return &Server{}
}

// Start runs the MCP server loop until the context is cancelled.
func (s *Server) Start(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}
