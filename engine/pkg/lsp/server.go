// Package lsp implements the FirmCode Language Server Protocol daemon for IDEs.
package lsp

import "context"

// Server exposes diagnostics and quick fixes over LSP stdio/sockets.
type Server struct{}

// NewServer creates a new FirmCode LSP server instance.
func NewServer() *Server {
	return &Server{}
}

// Start runs the LSP event loop until the context is cancelled.
func (s *Server) Start(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}
