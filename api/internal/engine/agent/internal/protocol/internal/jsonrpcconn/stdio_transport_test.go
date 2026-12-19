package jsonrpcconn_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestJSONRPCStdioTransport_SendsOneLinePerMessage(t *testing.T) {
	conn, peer := openStdioConn(t)

	require.NoError(t, conn.Notify("first", nil))
	require.NoError(t, conn.Notify("second", nil))

	require.Equal(t, "first", mustReadJSONRPCRequest(t, peer).Method)
	require.Equal(t, "second", mustReadJSONRPCRequest(t, peer).Method)
}

func TestJSONRPCStdioTransport_SendAfterTheChildClosedItsEndFails(t *testing.T) {
	conn := serveStdio(t, func(peer *testutil.LinePeer) { _ = peer.Close() })

	_, err := conn.Call(t.Context(), "initialize", nil)

	require.Error(t, err)
}

func TestJSONRPCStdioTransport_BlankLinesBetweenMessagesAreSkipped(t *testing.T) {
	conn, peer := openStdioConn(t)
	require.NoError(t, peer.Write([]byte("")))
	require.NoError(t, peer.Write([]byte("   ")))
	require.NoError(t, peer.WriteJSON(map[string]any{"method": "after-blank"}))

	require.Equal(t, "after-blank", (<-conn.Frames()).Method)
}
