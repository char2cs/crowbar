package engine_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func startDevelopFake(
	t *testing.T,
	mode string,
	socket string,
	timeouts engine.Timeouts,
) (
	*engine.Process,
	error,
) {
	t.Helper()
	home, err := sandbox.NewHome(t.TempDir())
	require.NoError(t, err)
	exe, err := os.Executable()
	require.NoError(t, err)
	return engine.Start(context.Background(), engine.Spec{
		Binary:   daemon.Binary{Path: exe, Readiness: daemon.ReadyHealth},
		Home:     home,
		Env:      map[string]string{fakeModeEnv: mode, fakeSocketEnv: socket},
		Version:  daemon.V0,
		Timeouts: timeouts,
	})
}

func TestDevelopAddress(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "s")
	tests := []struct {
		name    string
		mode    string
		wantErr string
	}{
		{name: "paths reports the socket", mode: developMode},
		{name: "paths exits non-zero", mode: "paths-fail", wantErr: "develop address"},
		{name: "paths prints invalid json", mode: "paths-garbage", wantErr: "develop address: decode"},
		{name: "paths reports an empty socket", mode: "paths-empty", wantErr: engine.ErrNoSocket.Error()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			process, err := startDevelopFake(t, tc.mode, socket, quick())
			requireDevelopStart(t, process, err, tc.wantErr, socket)
		})
	}
}

func requireDevelopStart(
	t *testing.T,
	process *engine.Process,
	err error,
	wantErr string,
	socket string,
) {
	t.Helper()
	if wantErr != "" {
		require.ErrorContains(t, err, wantErr)
		require.Nil(t, process)
		return
	}
	require.NoError(t, err)
	t.Cleanup(func() { _ = process.Stop(context.Background()) })
	require.Equal(t, "unix://"+socket, process.Address())
	require.NoError(t, process.WaitHealthy(context.Background()))
}
