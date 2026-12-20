package system

import (
	mcp "github.com/maccavelli/go-mcp-lib/mcp"
	"github.com/maccavelli/mcp-server-magictools/fleet/diagnostics"

	"github.com/maccavelli/mcp-server-duckduckgo/internal/registry"
)

// Register registers system tools with the global registry.
func Register(lb *diagnostics.Buffer) {
	registry.Global.Register(&diagnosticToolShim{buffer: lb})
}

type diagnosticToolShim struct {
	buffer *diagnostics.Buffer
}

func (t *diagnosticToolShim) Name() string { return "get_internal_logs" }

func (t *diagnosticToolShim) Register(s *mcp.Server) {
	if err := diagnostics.RegisterTool(s, t.buffer, "duckduckgo", nil); err != nil {
		panic(err)
	}
}
