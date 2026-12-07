package engine_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func TestFreePort(t *testing.T) {
	port, err := engine.FreePort(t.Context())
	require.NoError(t, err)
	require.Positive(t, port)
}

func TestDeviceListener(t *testing.T) {
	flag, url := engine.DeviceListener(4242)
	require.Equal(t, "tcp://0.0.0.0:4242", flag)
	require.Equal(t, "https://127.0.0.1:4242", url)
}
