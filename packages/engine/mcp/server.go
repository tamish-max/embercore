// Package mcp exposes Embercore agents as MCP (Model Context Protocol) tools.
package mcp

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/mark3labs/mcp-go/server"

	"github.com/embercore-labs/embercore/packages/engine/agents/apollo"
	"github.com/embercore-labs/embercore/packages/engine/agents/athena"
	"github.com/embercore-labs/embercore/packages/engine/agents/hephaestus"
	"github.com/embercore-labs/embercore/packages/engine/agents/hermes"
	"github.com/embercore-labs/embercore/packages/engine/agents/hestia"
	"github.com/embercore-labs/embercore/packages/engine/internal/provider"
)

// Version is set at build time.
var Version = "dev"

// Server wraps the mcp-go server and registers Embercore tools.
type Server struct {
	athena     *athena.Athena
	hermes     *hermes.Hermes
	apollo     *apollo.Apollo
	hephaestus *hephaestus.Hephaestus
	hestia     *hestia.Hestia

	mcpServer *server.MCPServer
}

// Option configures a Server.
type Option func(*Server)

// WithProvider sets the LLM provider and initialises all agents.
func WithProvider(p provider.Provider) Option {
	return func(s *Server) {
		s.apollo = apollo.New(apollo.WithProvider(p))
		s.hephaestus = hephaestus.New(hephaestus.WithProvider(p))
	}
}

// WithHestia sets the persistence layer.
func WithHestia(h *hestia.Hestia) Option {
	return func(s *Server) {
		s.hestia = h
	}
}

// WithAthena overrides the Athena instance.
func WithAthena(a *athena.Athena) Option {
	return func(s *Server) { s.athena = a }
}

// WithHermes overrides the Hermes instance.
func WithHermes(h *hermes.Hermes) Option {
	return func(s *Server) { s.hermes = h }
}

// WithApollo overrides the Apollo instance.
func WithApollo(a *apollo.Apollo) Option {
	return func(s *Server) { s.apollo = a }
}

// WithHephaestus overrides the Hephaestus instance.
func WithHephaestus(h *hephaestus.Hephaestus) Option {
	return func(s *Server) { s.hephaestus = h }
}

// New creates an MCP Server and registers all Embercore tools.
func New(opts ...Option) (*Server, error) {
	s := &Server{}
	for _, o := range opts {
		o(s)
	}

	s.mcpServer = server.NewMCPServer(
		"embercore",
		Version,
		server.WithToolCapabilities(true),
	)

	registerTools(s)

	return s, nil
}

// Serve starts the MCP server on stdio transport, blocking until ctx is
// cancelled or the transport closes.
func (s *Server) Serve(ctx context.Context) error {
	slog.Info("embercore MCP server starting", "version", Version, "transport", "stdio")
	if err := server.ServeStdio(s.mcpServer); err != nil {
		return fmt.Errorf("mcp: serve: %w", err)
	}
	return nil
}
