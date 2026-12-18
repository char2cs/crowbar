package daemon_test

import (
	"os"
	"path/filepath"
	"testing"

	flowskit "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"

	"github.com/stretchr/testify/require"
)

func TestLocateBinary(t *testing.T) {
	existing := filepath.Join(t.TempDir(), "crowbar")
	require.NoError(t, os.WriteFile(existing, nil, 0o700))
	tests := []struct {
		name    string
		env     map[string]string
		want    string
		wantErr error
	}{
		{name: "set", env: map[string]string{"CROWBAR_FLOWS_BIN": existing}, want: existing},
		{name: "unset", wantErr: daemon.ErrNoBinary},
		{name: "missing file", env: map[string]string{"CROWBAR_FLOWS_BIN": existing + ".gone"}, wantErr: os.ErrNotExist},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			binary, err := daemon.LocateBinary(flowskit.Environ(tc.env).Get)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, binary.Path)
		})
	}
}

func TestLocateDevelopBuilds(t *testing.T) {
	existing := filepath.Join(t.TempDir(), "crowbar")
	require.NoError(t, os.WriteFile(existing, nil, 0o700))
	tests := []struct {
		name    string
		locate  func(func(string) string) (daemon.Binary, error)
		env     map[string]string
		want    string
		wantErr error
	}{
		{name: "dev", locate: daemon.LocateDevelopDev, env: map[string]string{"CROWBAR_FLOWS_DEVELOP_DEV": existing}, want: existing},
		{name: "release", locate: daemon.LocateDevelopRelease, env: map[string]string{"CROWBAR_FLOWS_DEVELOP_RELEASE": existing}, want: existing},
		{name: "dev unset", locate: daemon.LocateDevelopDev, env: map[string]string{"CROWBAR_FLOWS_DEVELOP_RELEASE": existing}, wantErr: daemon.ErrNoBinary},
		{name: "release unset", locate: daemon.LocateDevelopRelease, wantErr: daemon.ErrNoBinary},
		{name: "release missing file", locate: daemon.LocateDevelopRelease, env: map[string]string{"CROWBAR_FLOWS_DEVELOP_RELEASE": existing + ".gone"}, wantErr: os.ErrNotExist},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			binary, err := tc.locate(flowskit.Environ(tc.env).Get)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, binary.Path)
			require.Equal(t, daemon.ReadyHealth, binary.Readiness)
		})
	}
}
