package mcpserver

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/maccavelli/go-mcp-lib/transport"
	"github.com/maccavelli/mcp-server-magictools/fleet/orchestrator"
)

// Rows Q1 to Q5 and Q2a of
// docs/decisions/0019-MADR-move-fleet-to-magictools-and-adopt-go-mcp-lib-v0-2-0.md:
// a legacy ping with no params, null params or empty params succeeds through
// the production server at both legacy protocol revisions. No wall-clock
// deadline decides the result; the test context ends the connection.

// wireReply is the part of a JSON-RPC response this test reads.
type wireReply struct {
	ID     json.RawMessage `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// pingClient writes raw JSON-RPC lines to a server built by New and reads its
// replies by id.
type pingClient struct {
	t      *testing.T
	writer io.WriteCloser
	reader *bufio.Reader
}

func newPingClient(t *testing.T) *pingClient {
	t.Helper()
	clientReader, serverWriter := io.Pipe()
	serverReader, clientWriter := io.Pipe()
	handle, err := transport.IO(serverReader, serverWriter, nil)
	if err != nil {
		t.Fatalf("transport.IO: %v", err)
	}
	server, err := New("ping-test", "1")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	session, err := server.Connect(t.Context(), handle)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(func() {
		_ = clientWriter.Close()
		_ = clientReader.Close()
		_ = session.Shutdown(context.Background())
	})
	return &pingClient{t: t, writer: clientWriter, reader: bufio.NewReader(clientReader)}
}

// call sends one line and returns the raw reply line whose id is wantID.
func (c *pingClient) call(line string, wantID int) (string, wireReply) {
	c.t.Helper()
	if _, err := io.WriteString(c.writer, line+"\n"); err != nil {
		c.t.Fatalf("write %s: %v", line, err)
	}
	for {
		raw, err := c.reader.ReadString('\n')
		if err != nil {
			c.t.Fatalf("read reply to %s: %v", line, err)
		}
		var reply wireReply
		if err := json.Unmarshal([]byte(raw), &reply); err != nil {
			c.t.Fatalf("reply %q is not JSON: %v", raw, err)
		}
		if string(reply.ID) == itoa(wantID) {
			return strings.TrimSpace(raw), reply
		}
	}
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// checkPing initializes at revision, asserts the reply carries that revision
// (row Q2a), then sends the ping line and asserts an empty result.
func checkPing(t *testing.T, revision, name, line string) {
	t.Helper()
	client := newPingClient(t)
	initialize := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"` +
		revision + `","capabilities":{},"clientInfo":{"name":"ping-test-client","version":"1"}}}`
	raw, reply := client.call(initialize, 1)
	if reply.Error != nil {
		t.Fatalf("initialize rejected: %s", raw)
	}
	var result struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	if err := json.Unmarshal(reply.Result, &result); err != nil {
		t.Fatalf("initialize result %s: %v", raw, err)
	}
	if result.ProtocolVersion != revision {
		t.Fatalf("initialize reply protocolVersion = %q, want %q", result.ProtocolVersion, revision)
	}
	if _, err := io.WriteString(client.writer, `{"jsonrpc":"2.0","method":"notifications/initialized"}`+"\n"); err != nil {
		t.Fatalf("write initialized: %v", err)
	}
	raw, reply = client.call(line, 2)
	if reply.Error != nil {
		t.Errorf("ping %s at %s: error %d %q (reply %s)", name, revision, reply.Error.Code, reply.Error.Message, raw)
		return
	}
	if strings.TrimSpace(string(reply.Result)) != "{}" {
		t.Errorf("ping %s at %s: result %s, want {} (reply %s)", name, revision, reply.Result, raw)
	}
}

func TestLegacyPingThroughProductionServer(t *testing.T) {
	pings := []struct{ name, line string }{
		{"absent_params", `{"jsonrpc":"2.0","id":2,"method":"ping"}`},
		{"null_params", `{"jsonrpc":"2.0","id":2,"method":"ping","params":null}`},
		{"empty_params", `{"jsonrpc":"2.0","id":2,"method":"ping","params":{}}`},
	}
	for _, mode := range []string{"standalone", "orchestrated"} {
		t.Run(mode, func(t *testing.T) {
			if mode == "orchestrated" {
				t.Setenv("MCP_ORCHESTRATOR_OWNED", "true")
				if !orchestrator.Owned() {
					t.Fatal("orchestrator.Owned() is false with MCP_ORCHESTRATOR_OWNED=true")
				}
			}
			for _, revision := range []string{"2025-06-18", "2025-11-25"} {
				t.Run(revision, func(t *testing.T) {
					for _, ping := range pings {
						t.Run(ping.name, func(t *testing.T) {
							checkPing(t, revision, ping.name, ping.line)
						})
					}
				})
			}
		})
	}
}
