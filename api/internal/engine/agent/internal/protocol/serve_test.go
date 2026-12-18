package protocol_test

import (
	"encoding/json"
	"os/exec"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcconn"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestStartAPIDriver_PropagatesTheUnderlyingStartFailure(t *testing.T) {
	in, out, peer := testutil.StdioPipe(t)
	require.NoError(t, peer.Close())

	conn, err := protocol.StartAPIDriver(t.Context(), loadApidriverCodex(t), jsonrpcconn.JSONRPCStdio{In: in, Out: out}, nil)

	require.Error(t, err)
	assert.Nil(t, conn)
}

func TestStartAPIDriver_HandsBackAConnOverTheStdioPeer(t *testing.T) {
	in, out, peer := testutil.StdioPipe(t)
	go answerEveryCall(peer)

	conn, err := protocol.StartAPIDriver(t.Context(), loadApidriverCodex(t), jsonrpcconn.JSONRPCStdio{In: in, Out: out}, nil)

	require.NoError(t, err)
	assert.NotNil(t, conn.Events())
	assert.NoError(t, conn.Close())
}

func TestStartServe_PipesTheChildStdioThroughTheReturnedHandles(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "cat")
	stdio, err := protocol.StartServe(cmd)
	require.NoError(t, err)

	_, err = stdio.In.Write([]byte("ping\n"))
	require.NoError(t, err)
	buf := make([]byte, len("ping\n"))
	_, err = stdio.Out.Read(buf)

	require.NoError(t, err)
	assert.Equal(t, "ping\n", string(buf))
	require.NoError(t, stdio.In.Close())
	require.NoError(t, cmd.Wait())
	assert.NoError(t, stdio.Out.Close())
}

func TestStartServe_ACommandThatCannotStartIsAnError(t *testing.T) {
	_, err := protocol.StartServe(exec.CommandContext(t.Context(), "/nonexistent/crowbar-serve"))

	require.ErrorContains(t, err, "protocol: start serve")
}

func answerEveryCall(peer *testutil.LinePeer) {
	for {
		var req struct {
			ID json.RawMessage `json:"id"`
		}
		if peer.ReadJSON(&req) != nil {
			return
		}
		if len(req.ID) == 0 {
			continue
		}
		if peer.WriteJSON(map[string]any{"id": req.ID, "result": map[string]any{}}) != nil {
			return
		}
	}
}
