package engine_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func lookupIn(
	env map[string]string,
) func(string) string {
	return func(key string) string {
		return env[key]
	}
}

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
		{name: "unset", wantErr: engine.ErrNoBinary},
		{name: "missing file", env: map[string]string{"CROWBAR_FLOWS_BIN": existing + ".gone"}, wantErr: os.ErrNotExist},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			binary, err := engine.LocateBinary(lookupIn(tc.env))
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
		locate  func(func(string) string) (engine.Binary, error)
		env     map[string]string
		want    string
		wantErr error
	}{
		{name: "dev", locate: engine.LocateDevelopDev, env: map[string]string{"CROWBAR_FLOWS_DEVELOP_DEV": existing}, want: existing},
		{name: "release", locate: engine.LocateDevelopRelease, env: map[string]string{"CROWBAR_FLOWS_DEVELOP_RELEASE": existing}, want: existing},
		{name: "dev unset", locate: engine.LocateDevelopDev, env: map[string]string{"CROWBAR_FLOWS_DEVELOP_RELEASE": existing}, wantErr: engine.ErrNoBinary},
		{name: "release unset", locate: engine.LocateDevelopRelease, wantErr: engine.ErrNoBinary},
		{name: "release missing file", locate: engine.LocateDevelopRelease, env: map[string]string{"CROWBAR_FLOWS_DEVELOP_RELEASE": existing + ".gone"}, wantErr: os.ErrNotExist},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			binary, err := tc.locate(lookupIn(tc.env))
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, binary.Path)
			require.Equal(t, engine.ReadyHealth, binary.Readiness)
		})
	}
}
