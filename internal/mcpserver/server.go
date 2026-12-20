// Package mcpserver constructs the server's owned MCP runtime.
package mcpserver

import (
	"context"
	"fmt"
	"log/slog"

	mcp "github.com/maccavelli/go-mcp-lib/mcp"
	protocol "github.com/maccavelli/go-mcp-lib/protocol"
	"github.com/maccavelli/mcp-server-magictools/fleet/orchestrator"
)

// New constructs a server and installs metadata-only orchestrator telemetry.
func New(name, version string) (*mcp.Server, error) {
	server, err := mcp.NewServer(&mcp.ServerOptions{
		Implementation: &protocol.Implementation{Name: name, Version: version},
		Diagnostics: func(_ context.Context, event mcp.Diagnostic) {
			slog.Error("tool diagnostic", "event", event.Event, "tool", event.Tool, "detail", event.Detail, "cause", event.Cause)
		},
	})
	if err != nil {
		return nil, fmt.Errorf("initialize MCP server: %w", err)
	}
	if orchestrator.Owned() {
		if err := server.UseMiddleware(orchestrator.Middleware()); err != nil {
			return nil, fmt.Errorf("install orchestrator middleware: %w", err)
		}
	}
	return server, nil
}
