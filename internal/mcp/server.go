// Package mcp exposes the ContactsHQ contact catalogue over the Model Context Protocol,
// so an AI assistant can list, search and edit the authenticated user's contacts. It is a
// protocol veneer: every tool calls ContactService exactly as the HTTP handlers do, adds
// no state of its own, and owns no data (spec 009).
package mcp

import (
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"

	"github.com/gumeniukcom/contactshq/internal/service"
)

// Prefix is where the MCP endpoint is mounted. Like the CardDAV prefix, it is not
// configurable: the README's connection instructions write it literally.
const Prefix = "/mcp"

// ServerOptions carries what the tools need. Version is injected at construction the
// same way handler.Services carries it; the fallback is "dev".
type ServerOptions struct {
	Version        string
	Contacts       *service.ContactService
	Logger         *zap.Logger
	MaxResultBytes int
}

// NewServer builds the MCP server with the five v1 tools. Capabilities advertised:
// tools only — no prompts, no resources (spec 009 FR-003).
func NewServer(opts ServerOptions) *sdkmcp.Server {
	version := opts.Version
	if version == "" {
		version = "dev"
	}
	server := sdkmcp.NewServer(&sdkmcp.Implementation{Name: "contactshq", Version: version}, nil)

	deps := toolDeps{
		contacts:       opts.Contacts,
		logger:         opts.Logger,
		maxResultBytes: opts.MaxResultBytes,
	}
	addListContactsTool(server, deps)
	addGetContactTool(server, deps)
	addCreateContactTool(server, deps)
	addUpdateContactTool(server, deps)
	addDeleteContactTool(server, deps)

	return server
}
