package protocol_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestApidriverWire_AHealthyConnectionDoesNotOverflow(t *testing.T) {
	stdio, _ := scriptedApidriverServer(t, nil)
	drv := startApidriver(t, loadApidriverCodex(t), stdio, nil)

	assert.False(t, drv.Overflowed())
}

func TestApidriverWire_CloseClosesTheUnderlyingConnectionAndTheEvents(t *testing.T) {
	in, out, peer := testutil.StdioPipe(t)
	go serveApidriverHandshake(peer, func(*testutil.LinePeer) {})
	drv := startApidriver(t, loadApidriverCodex(t), protocol.JSONRPCStdio{In: in, Out: out}, nil)

	require.NoError(t, drv.Close())

	requireApidriverEventsClosed(t, drv)
	_, err := in.Write([]byte("{}\n"))
	require.ErrorIs(t, err, os.ErrClosed)
}
