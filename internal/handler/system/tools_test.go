package system

import (
	"testing"

	"github.com/maccavelli/go-mcp-lib/fleet/diagnostics"
	mcp "github.com/maccavelli/go-mcp-lib/mcp"
	protocol "github.com/maccavelli/go-mcp-lib/protocol"
)

func TestRegister(t *testing.T) {
	buffer, err := diagnostics.NewBuffer(diagnostics.BufferOptions{})
	if err != nil {
		t.Fatal(err)
	}
	Register(buffer)
	shim := &diagnosticToolShim{buffer: buffer}
	if shim.Name() != "get_internal_logs" {
		t.Errorf("name=%s", shim.Name())
	}
	server, err := mcp.NewServer(&mcp.ServerOptions{Implementation: &protocol.Implementation{Name: "test", Version: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	shim.Register(server)
}
