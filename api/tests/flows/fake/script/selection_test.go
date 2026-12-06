package script_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestFromEnv(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.yaml")
	require.NoError(t, os.WriteFile(good, []byte("steps: [{do: hang}]\n"), 0o600))
	tests := []struct {
		name    string
		env     map[string]string
		wantErr error
	}{
		{name: "selected", env: map[string]string{script.EnvScript: good}},
		{name: "unset", env: map[string]string{}, wantErr: script.ErrNoScript},
		{name: "empty", env: map[string]string{script.EnvScript: ""}, wantErr: script.ErrNoScript},
		{name: "missing file", env: map[string]string{script.EnvScript: filepath.Join(dir, "none.yaml")}, wantErr: os.ErrNotExist},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			selected, err := script.FromEnv(envLookup(tc.env))
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.wantErr == nil, len(selected.Steps) == 1)
		})
	}
}

func envLookup(
	env map[string]string,
) (
	lookup func(string) (string, bool),
) {
	return func(
		key string,
	) (
		value string,
		set bool,
	) {
		value, set = env[key]
		return value, set
	}
}
