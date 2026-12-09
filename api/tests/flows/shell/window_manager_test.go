package shell_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell"
)

func TestWindowManagerIsReadyOnceTheProbeSeesItOwnTheRoot(t *testing.T) {
	t.Setenv(stubEnv, stubXvfb)
	manager, err := shell.StartWindowManager(context.Background(), os.Args[0], os.Args[0], ":"+stubDisplay)
	require.NoError(t, err)
	require.NoError(t, manager.Stop())
}

func TestWindowManagerRefusals(t *testing.T) {
	tests := []struct {
		name    string
		binary  string
		wantErr error
	}{
		{name: "binary is missing", binary: filepath.Join(t.TempDir(), "missing"), wantErr: fs.ErrNotExist},
		{name: "exits before owning the root", binary: "/bin/true", wantErr: shell.ErrManagerExited},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := shell.StartWindowManager(context.Background(), tc.binary, "/bin/false", ":"+stubDisplay)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestWindowManagerGivesUpWhenItsContextEnds(t *testing.T) {
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	t.Setenv(stubEnv, stubHang)
	_, err := shell.StartWindowManager(cancelled, os.Args[0], "/bin/false", ":"+stubDisplay)
	require.ErrorIs(t, err, context.Canceled)
}
