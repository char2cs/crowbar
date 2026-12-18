package host

import (
	"os"
	"path/filepath"
	"testing"

	flowskit "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/stretchr/testify/require"
)

type mapEnv map[string]string

func (e mapEnv) Lookup(
	name string,
) (
	value string,
	set bool,
) {
	value, set = e[name]
	return value, set
}

func TestOpenHome(t *testing.T) {
	root := t.TempDir()
	inside := filepath.Join(root, "claude")
	require.NoError(t, os.MkdirAll(inside, 0o700))
	outside := t.TempDir()
	script := filepath.Join(root, "script.yaml")
	tests := []struct {
		name    string
		env     map[string]string
		wantErr error
	}{
		{name: "inside the script directory", env: map[string]string{"CLAUDE_CONFIG_DIR": inside}},
		{name: "unset", env: map[string]string{}, wantErr: ErrUnsafeHome},
		{name: "outside", env: map[string]string{"CLAUDE_CONFIG_DIR": outside}, wantErr: ErrUnsafeHome},
		{name: "missing directory", env: map[string]string{"CLAUDE_CONFIG_DIR": filepath.Join(root, "nope")}, wantErr: os.ErrNotExist},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := OpenHome(flowskit.Environ(tc.env).Lookup, script)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestHomeSessions(t *testing.T) {
	root := t.TempDir()
	home, err := OpenHome(flowskit.Environ(map[string]string{"CLAUDE_CONFIG_DIR": root}).Lookup, filepath.Join(root, "script.yaml"))
	require.NoError(t, err)
	require.Equal(t, filepath.Join(home.Dir, "projects", "-ws-a", "s1.jsonl"), home.TranscriptPath("/ws/a", "s1"))
	require.False(t, home.HasSession("/ws/a", "s1"))
	require.NoError(t, home.WriteSession("/ws/a", "s1"))
	require.True(t, home.HasSession("/ws/a", "s1"))
	require.False(t, home.HasSession("/ws/b", "s1"))
}

func TestHomeRefusals(t *testing.T) {
	root := t.TempDir()
	home, err := OpenHome(flowskit.Environ(map[string]string{"CLAUDE_CONFIG_DIR": root}).Lookup, filepath.Join(root, "script.yaml"))
	require.NoError(t, err)
	require.False(t, home.Refused("s1"))
	require.NoError(t, home.Refuse("s1"))
	require.True(t, home.Refused("s1"))
	require.False(t, home.Refused("s2"))
}

func TestHomeRecordLaunchAppendsEachLaunchOfASession(t *testing.T) {
	root := t.TempDir()
	home, err := OpenHome(flowskit.Environ(map[string]string{"CLAUDE_CONFIG_DIR": root}).Lookup, filepath.Join(root, "script.yaml"))
	require.NoError(t, err)
	require.NoError(t, home.RecordLaunch("s1", []string{"--session-id", "s1"}, "/work", 7))
	require.NoError(t, home.RecordLaunch("s1", []string{"--resume", "s1"}, "/other", 8))
	recorded, err := os.ReadFile(filepath.Join(root, "fake-claude-launches", "s1"))
	require.NoError(t, err)
	require.Equal(t, "argv: --session-id s1\ncwd: /work\npid: 7\nargv: --resume s1\ncwd: /other\npid: 8\n", string(recorded))
}
