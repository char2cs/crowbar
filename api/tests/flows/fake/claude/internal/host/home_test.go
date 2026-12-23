package host

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	flowskit "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/stretchr/testify/require"
)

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
	require.True(t, home.HasSession("/ws/b", "s1"))
	require.False(t, home.HasSession("/ws/b", "s2"))
}

type sessionSearch struct {
	name  string
	holds []string
	from  string
	found bool
	kept  string
}

func (tc sessionSearch) run(t *testing.T) {
	root := t.TempDir()
	home, err := OpenHome(flowskit.Environ(map[string]string{"CLAUDE_CONFIG_DIR": root}).Lookup, filepath.Join(root, "script.yaml"))
	require.NoError(t, err)
	for _, cwd := range tc.holds {
		writeTranscript(t, home, cwd)
	}

	require.Equal(t, tc.found, home.HasSession(tc.from, "s1"))
	require.Equal(t, filepath.Join(home.Dir, "projects", tc.kept, "s1.jsonl"), home.SessionPath(tc.from, "s1"))
}

func writeTranscript(
	t *testing.T,
	home Home,
	cwd string,
) {
	t.Helper()
	transcript := home.TranscriptPath(cwd, "s1")
	require.NoError(t, os.MkdirAll(filepath.Dir(transcript), DirectoryMode))
	require.NoError(t, os.WriteFile(transcript, nil, FileMode))
}

func TestHomeFindsASessionByIDFromAnyDirectory(t *testing.T) {
	tests := []sessionSearch{
		{name: "its own directory", holds: []string{"/ws/a"}, from: "/ws/a", found: true, kept: "-ws-a"},
		{name: "one other project", holds: []string{"/ws/a"}, from: "/ws/b", found: true, kept: "-ws-a"},
		{name: "no project", from: "/ws/b", kept: "-ws-b"},
		{name: "two other projects", holds: []string{"/ws/a", "/ws/c"}, from: "/ws/b", kept: "-ws-b"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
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
	require.NoError(t, home.RecordLaunch("s1", []string{"--session-id", "s1"}, "/work", 7, time.Unix(0, 11)))
	require.NoError(t, home.RecordReady("s1", time.Unix(0, 13)))
	require.NoError(t, home.RecordLaunch("s1", []string{"--resume", "s1"}, "/other", 8, time.Unix(0, 14)))
	recorded, err := os.ReadFile(filepath.Join(root, "fake-claude-launches", "s1"))
	require.NoError(t, err)
	require.Equal(t, "argv: --session-id s1\ncwd: /work\npid: 7\nat: 11\nready: 13\nargv: --resume s1\ncwd: /other\npid: 8\nat: 14\n", string(recorded))
}

func TestHomeRecordInputAppendsEachLineOfASession(t *testing.T) {
	root := t.TempDir()
	home, err := OpenHome(flowskit.Environ(map[string]string{"CLAUDE_CONFIG_DIR": root}).Lookup, filepath.Join(root, "script.yaml"))
	require.NoError(t, err)
	require.NoError(t, home.RecordInput("s1", "one", time.Unix(0, 11)))
	require.NoError(t, home.RecordInput("s1", "two", time.Unix(0, 12)))
	recorded, err := os.ReadFile(filepath.Join(root, "fake-claude-inputs", "s1"))
	require.NoError(t, err)
	require.Equal(t, "line: one\nat: 11\nline: two\nat: 12\n", string(recorded))
}
