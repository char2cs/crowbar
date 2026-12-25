package sandbox_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"

	"github.com/stretchr/testify/require"
)

func TestFreePort(t *testing.T) {
	port, err := sandbox.FreePort(t.Context())
	require.NoError(t, err)
	require.GreaterOrEqual(t, port, 10000)
	require.Less(t, port, 30000, "no :0 bind or outgoing connection is ever given this port")
}

func TestDeviceListener(t *testing.T) {
	flag, url := sandbox.DeviceListener(4242)
	require.Equal(t, "tcp://0.0.0.0:4242", flag)
	require.Equal(t, "https://127.0.0.1:4242", url)
}
