package jsonrpcconn_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/connectref"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/jsonrpcconn"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

func TestNew_ClosingTheWireClosesTheStdio(t *testing.T) {
	in, out, _ := peer.StdioPipe(t)
	wire := jsonrpcconn.New(connectref.Stdio{In: in, Out: out})

	require.NoError(t, wire.Close())
	_, err := in.Write([]byte("x"))

	require.Error(t, err)
}
