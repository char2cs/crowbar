package jsonrpcconn_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

func TestJSONRPCStdioTransport_SendsOneLinePerMessage(t *testing.T) {
	conn, linePeer := openStdioConn(t)

	require.NoError(t, conn.Notify("first", nil))
	require.NoError(t, conn.Notify("second", nil))

	require.Equal(t, "first", mustReadJSONRPCRequest(t, linePeer).Method)
	require.Equal(t, "second", mustReadJSONRPCRequest(t, linePeer).Method)
}

func TestJSONRPCStdioTransport_SendAfterTheChildClosedItsEndFails(t *testing.T) {
	conn := serveStdio(t, func(linePeer *peer.LinePeer) { _ = linePeer.Close() })

	_, err := conn.Call(t.Context(), "initialize", nil)

	require.Error(t, err)
}

func TestJSONRPCStdioTransport_BlankLinesBetweenMessagesAreSkipped(t *testing.T) {
	conn, linePeer := openStdioConn(t)
	require.NoError(t, linePeer.Write([]byte("")))
	require.NoError(t, linePeer.Write([]byte("   ")))
	require.NoError(t, linePeer.WriteJSON(map[string]any{"method": "after-blank"}))

	require.Equal(t, "after-blank", (<-conn.Frames()).Method)
}
