package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

type launchWant struct {
	err     error
	fail    bool
	session string
	resumed bool
	prompt  string
}

func assertLaunch(
	t *testing.T,
	launch Launch,
	err error,
	want launchWant,
) {
	t.Helper()
	if want.fail {
		require.Error(t, err)
		return
	}
	require.ErrorIs(t, err, want.err)
	if want.err != nil {
		return
	}
	require.Equal(t, want.session, launch.Session.wire.SessionID)
	require.Equal(t, want.resumed, launch.Resumed)
	require.Equal(t, want.prompt, launch.Prompt)
}

func TestOpenLaunch(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	require.NoError(t, os.MkdirAll(home, 0o700))
	scriptPath := filepath.Join(root, "script.yaml")
	require.NoError(t, os.WriteFile(scriptPath, []byte("steps:\n  - {do: sleep, ms: 1}\n"), 0o600))
	cwd := filepath.Join(root, "ws")
	known, err := OpenHome(lookupOf(map[string]string{"CLAUDE_CONFIG_DIR": home}), scriptPath)
	require.NoError(t, err)
	require.NoError(t, known.WriteSession(cwd, "kept"))
	require.NoError(t, known.WriteSession(cwd, "lost"))
	require.NoError(t, known.Refuse("lost"))
	good := map[string]string{"CROWBAR_FAKE_SCRIPT": scriptPath, "CLAUDE_CONFIG_DIR": home}
	tests := []struct {
		name        string
		lookup      map[string]string
		invocation  Invocation
		wantErr     error
		wantFail    bool
		wantSession string
		wantResumed bool
	}{
		{name: "fixed session id", lookup: good, invocation: Invocation{SessionID: "fixed", Prompt: "hi"}, wantSession: "fixed"},
		{name: "resume of a kept session", lookup: good, invocation: Invocation{Resume: "kept"}, wantSession: "kept", wantResumed: true},
		{name: "resume wins over a session id", lookup: good, invocation: Invocation{Resume: "kept", SessionID: "other"}, wantSession: "kept", wantResumed: true},
		{name: "resume of an unknown session", lookup: good, invocation: Invocation{Resume: "unknown"}, wantErr: ErrNoConversation},
		{name: "resume of a lost session", lookup: good, invocation: Invocation{Resume: "lost"}, wantErr: ErrNoConversation},
		{name: "no script", lookup: map[string]string{"CLAUDE_CONFIG_DIR": home}, wantErr: script.ErrNoScript},
		{name: "no home", lookup: map[string]string{"CROWBAR_FAKE_SCRIPT": scriptPath}, wantErr: ErrUnsafeHome},
		{name: "bad settings", lookup: good, invocation: Invocation{Settings: filepath.Join(root, "none.json")}, wantErr: os.ErrNotExist},
		{name: "bad mcp config", lookup: good, invocation: Invocation{MCPConfig: "{"}, wantFail: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := Environment{Lookup: lookupOf(tc.lookup), Cwd: cwd, Stdin: strings.NewReader(""), Sleeper: Sleep}
			launch, err := OpenLaunch(env, tc.invocation, NewScreen(&strings.Builder{}))
			assertLaunch(t, launch, err, launchWant{err: tc.wantErr, fail: tc.wantFail, session: tc.wantSession, resumed: tc.wantResumed, prompt: tc.invocation.Prompt})
		})
	}
}

func TestOpenLaunchRecordsItsArgvCwdAndPid(t *testing.T) {
	root := t.TempDir()
	scriptPath := filepath.Join(root, "script.yaml")
	require.NoError(t, os.WriteFile(scriptPath, []byte("steps:\n  - {do: sleep, ms: 1}\n"), 0o600))
	env := Environment{
		Args:   []string{"--session-id", "fixed"},
		Lookup: lookupOf(map[string]string{"CROWBAR_FAKE_SCRIPT": scriptPath, "CLAUDE_CONFIG_DIR": root}),
		Cwd:    root, Stdin: strings.NewReader(""), Sleeper: Sleep,
	}
	_, err := OpenLaunch(env, Invocation{SessionID: "fixed"}, NewScreen(&strings.Builder{}))
	require.NoError(t, err)
	recorded, err := os.ReadFile(filepath.Join(root, "fake-claude-launches", "fixed"))
	require.NoError(t, err)
	require.Contains(t, string(recorded), "argv: --session-id fixed\ncwd: "+root+"\npid: "+strconv.Itoa(os.Getpid())+"\n")
}

func TestOpenLaunchRecordsARefusedResume(t *testing.T) {
	root := t.TempDir()
	scriptPath := filepath.Join(root, "script.yaml")
	require.NoError(t, os.WriteFile(scriptPath, []byte("steps:\n  - {do: sleep, ms: 1}\n"), 0o600))
	env := Environment{
		Args:   []string{"--resume", "unknown"},
		Lookup: lookupOf(map[string]string{"CROWBAR_FAKE_SCRIPT": scriptPath, "CLAUDE_CONFIG_DIR": root}),
		Cwd:    root, Stdin: strings.NewReader(""), Sleeper: Sleep,
	}
	_, err := OpenLaunch(env, Invocation{Resume: "unknown"}, NewScreen(&strings.Builder{}))
	require.ErrorIs(t, err, ErrNoConversation)
	recorded, err := os.ReadFile(filepath.Join(root, "fake-claude-launches", "unknown"))
	require.NoError(t, err)
	require.Contains(t, string(recorded), "argv: --resume unknown\ncwd: "+root+"\n")
}

func TestOpenLaunchGeneratesASessionId(t *testing.T) {
	root := t.TempDir()
	scriptPath := filepath.Join(root, "script.yaml")
	require.NoError(t, os.WriteFile(scriptPath, []byte("steps:\n  - {do: sleep, ms: 1}\n"), 0o600))
	env := Environment{
		Lookup: lookupOf(map[string]string{"CROWBAR_FAKE_SCRIPT": scriptPath, "CLAUDE_CONFIG_DIR": root}),
		Cwd:    root, Stdin: strings.NewReader(""), Sleeper: Sleep,
	}
	first, err := OpenLaunch(env, Invocation{}, NewScreen(&strings.Builder{}))
	require.NoError(t, err)
	second, err := OpenLaunch(env, Invocation{}, NewScreen(&strings.Builder{}))
	require.NoError(t, err)
	require.Len(t, first.Session.wire.SessionID, 36)
	require.NotEqual(t, first.Session.wire.SessionID, second.Session.wire.SessionID)
}

func TestOpenLaunchRefusesAPromptItCannotLaunchWith(t *testing.T) {
	root := t.TempDir()
	scriptPath := filepath.Join(root, "script.yaml")
	require.NoError(t, os.WriteFile(scriptPath, []byte("steps:\n  - {do: refuse-launch, on: no CLI}\n"), 0o600))
	lookup := lookupOf(map[string]string{"CROWBAR_FAKE_SCRIPT": scriptPath, "CLAUDE_CONFIG_DIR": filepath.Join(root, "home")})
	require.NoError(t, os.MkdirAll(filepath.Join(root, "home"), 0o700))
	tests := []struct {
		name    string
		prompt  string
		wantErr error
	}{
		{name: "a prompt the CLI refuses", prompt: "a prompt no CLI will see", wantErr: ErrLaunchRefused},
		{name: "another prompt", prompt: "hello"},
		{name: "no prompt at all"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := Environment{Lookup: lookup, Cwd: root, Stdin: strings.NewReader(""), Sleeper: Sleep}
			_, err := OpenLaunch(env, Invocation{Prompt: tc.prompt}, NewScreen(&strings.Builder{}))
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}
