package real_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/real"
)

func seedHome(
	t *testing.T,
	files map[string]string,
) string {
	t.Helper()
	home := t.TempDir()
	for name, body := range files {
		path := filepath.Join(home, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	}
	return home
}

func TestMissing(t *testing.T) {
	cases := []struct {
		name    string
		files   map[string]string
		missing []string
	}{
		{name: "empty home", files: nil, missing: []string{"claude", "codex", "hermes"}},
		{
			name: "all present",
			files: map[string]string{
				".claude/.credentials.json": "{}",
				".codex/auth.json":          "{}",
				".hermes/.env":              "KEY=1",
			},
			missing: nil,
		},
		{
			name: "empty file counts as absent",
			files: map[string]string{
				".claude/.credentials.json": "{}",
				".codex/auth.json":          "",
				".hermes/auth.json":         "{}",
			},
			missing: []string{"codex"},
		},
		{
			name:    "only hermes",
			files:   map[string]string{".hermes/auth.json": "{}"},
			missing: []string{"claude", "codex"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := seedHome(t, tc.files)
			assert.Equal(t, tc.missing, real.Missing(home, real.Providers()))
		})
	}
}
