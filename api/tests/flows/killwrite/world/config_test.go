package world_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

func TestConfigFromEnv_RefusesWhatIsMissing(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "crowbar")
	require.NoError(t, os.WriteFile(binary, nil, 0o700))
	tests := []struct {
		name string
		env  map[string]string
		want error
	}{
		{name: "nothing set", env: map[string]string{}, want: daemon.ErrNoBinary},
		{name: "no branch-out script", env: map[string]string{"CROWBAR_FLOWS_BIN": binary}, want: world.ErrNotConfigured},
		{name: "no package", env: map[string]string{
			"CROWBAR_FLOWS_BIN":      binary,
			world.EnvBranchOutScript: "script.yaml",
		}, want: world.ErrNotConfigured},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := world.ConfigFromEnv(lookupIn(tc.env))
			require.ErrorIs(t, err, tc.want)
		})
	}
}

func lookupIn(
	env map[string]string,
) func(string) string {
	return func(name string) string { return env[name] }
}
