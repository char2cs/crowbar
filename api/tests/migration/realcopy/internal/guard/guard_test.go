package guard_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/realcopy/internal/guard"
)

func TestRefuseProtected(t *testing.T) {
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)
	t.Setenv("CODEX_HOME", filepath.Join(userHome, "elsewhere", "codex"))
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("HERMES_HOME", "")
	t.Setenv("CROWBAR_HOME", "")
	live := filepath.Join(userHome, ".crowbar")
	require.NoError(t, os.MkdirAll(filepath.Join(live, "state"), 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(userHome, ".claude"), 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(userHome, "elsewhere", "codex"), 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(userHome, "copy"), 0o700))
	link := filepath.Join(userHome, "copy", "link")
	require.NoError(t, os.Symlink(live, link))
	cases := []struct {
		name   string
		source string
		check  func(*testing.T, string)
	}{
		{"live home", live, assertRefused},
		{"inside live home", filepath.Join(live, "state"), assertRefused},
		{"claude home", filepath.Join(userHome, ".claude"), assertRefused},
		{"codex home from env", filepath.Join(userHome, "elsewhere", "codex"), assertRefused},
		{"hermes home not yet created", filepath.Join(userHome, ".hermes"), assertRefused},
		{"user home holding the live home", userHome, assertRefused},
		{"symlink to live home", link, assertRefused},
		{"unrelated copy", filepath.Join(userHome, "copy", "store"), assertAllowed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.check(t, tc.source)
		})
	}
}

func assertRefused(
	t *testing.T,
	source string,
) {
	t.Helper()
	require.ErrorIs(t, guard.RefuseProtected(source), guard.ErrProtected)
}

func assertAllowed(
	t *testing.T,
	source string,
) {
	t.Helper()
	require.NoError(t, guard.RefuseProtected(source))
}
