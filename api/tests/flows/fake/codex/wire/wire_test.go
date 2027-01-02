package wire_test

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"
	"github.com/char2cs/crowbar/api/tests/flows/fake/mcp"
	"github.com/char2cs/crowbar/api/tests/flows/fake/mcp/rpc"
)

func TestWireSpeaksJSONRPC2(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: garbage, event: weird}]\n")
	r.Begin()
	messages := r.Turn("go")
	for _, received := range messages {
		if received.Raw == "" {
			require.Equal(t, "2.0", received.JSONRPC, received.Method)
		}
	}
	require.Contains(t, testkit.Trace(messages), "weird")
}

func TestWireDeliversRawLinesVerbatim(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: garbage, event: tool_post, raw: '{oops'}]\n")
	r.Begin()
	messages := r.Turn("go")
	var raws []string
	for _, received := range messages {
		if received.Raw != "" {
			raws = append(raws, received.Raw)
		}
	}
	require.Equal(t, []string{"{oops"}, raws)
}

type brokenWriter struct{}

func (brokenWriter) Write(
	_ []byte,
) (
	n int,
	err error,
) {
	return 0, io.ErrClosedPipe
}

func TestWireWriteFailureEndsTheServer(t *testing.T) {
	plan, err := fake.Parse([]byte("steps: [{do: hang}]\n"))
	require.NoError(t, err)
	server, err := codex.New(plan, port.SystemPacer, port.Sequence("id"), port.NewFileSessions(t.TempDir()), mcp.NewMCPClient(rpc.MCPConfig{}))
	require.NoError(t, err)
	input := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n")
	require.ErrorIs(t, server.Serve(context.Background(), input, brokenWriter{}), io.ErrClosedPipe)
}
