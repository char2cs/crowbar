package fakedaemon_test

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
)

func TestServeRejectsAnUnknownBehaviourFlag(t *testing.T) {
	err := fakedaemon.Serve(serving.ScriptName + serving.ScriptSplit + "nonsense")

	require.ErrorContains(t, err, "unknown behaviour flag")
}

func TestServeReplacesTheSocketADeadEngineLeft(t *testing.T) {
	dir, err := os.MkdirTemp("", "kw")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })
	t.Setenv("TMPDIR", dir)
	t.Chdir(t.TempDir())
	socket := filepath.Join(dir, fmt.Sprintf("kw-%d", os.Getpid()))
	require.NoError(t, os.WriteFile(socket, nil, 0o600))
	served := make(chan error, 1)

	go func() { served <- fakedaemon.Serve(serving.ScriptName) }()

	require.Eventually(t, func() bool {
		conn, dialErr := (&net.Dialer{}).DialContext(t.Context(), "unix", socket)
		return dialErr == nil && conn.Close() == nil
	}, 5*time.Second, time.Millisecond)
	require.NoError(t, syscall.Kill(os.Getpid(), syscall.SIGTERM))
	require.NoError(t, <-served)
}
