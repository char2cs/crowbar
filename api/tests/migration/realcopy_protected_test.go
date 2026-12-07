package migration_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRefuseProtected_HomesNamedByEnvironment(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cases := []struct {
		name string
		env  string
	}{
		{"claude", "CLAUDE_CONFIG_DIR"},
		{"codex", "CODEX_HOME"},
		{"hermes", "HERMES_HOME"},
		{"crowbar", "CROWBAR_HOME"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), tc.name)
			require.NoError(t, os.MkdirAll(dir, 0o700))
			t.Setenv(tc.env, dir)
			assertRefused(t, dir)
		})
	}
}
