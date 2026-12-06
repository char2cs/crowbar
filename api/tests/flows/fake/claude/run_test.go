package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type rig struct {
	env      Environment
	receiver *hookReceiver
	out      *watchedBuffer
	sleeper  *recordedSleeper
	root     string
}

func newRig(
	t *testing.T,
	scriptYAML string,
	args []string,
	stdin io.Reader,
) *rig {
	t.Helper()
	receiver := &hookReceiver{replies: map[string][]string{}, seen: make(chan string, 64)}
	server := httptest.NewServer(receiver)
	t.Cleanup(server.Close)
	root := t.TempDir()
	scriptPath := filepath.Join(root, "script.yaml")
	require.NoError(t, os.WriteFile(scriptPath, []byte(scriptYAML), 0o600))
	home := filepath.Join(root, "home")
	require.NoError(t, os.MkdirAll(home, 0o700))
	registrations := map[string][]map[string]any{}
	for event, route := range hookRoutes() {
		if event == "statusLine" {
			continue
		}
		hook := map[string]any{"type": "http", "url": server.URL + "/hooks/" + route}
		registrations[event] = []map[string]any{{"hooks": []map[string]any{hook}}}
	}
	document, err := json.Marshal(map[string]any{"hooks": registrations})
	require.NoError(t, err)
	settingsPath := filepath.Join(root, "settings.json")
	require.NoError(t, os.WriteFile(settingsPath, document, 0o600))
	out := newWatchedBuffer()
	sleeper := &recordedSleeper{}
	env := Environment{
		Args:    append([]string{"--settings", settingsPath}, args...),
		Lookup:  lookupOf(map[string]string{"CROWBAR_FAKE_SCRIPT": scriptPath, "CLAUDE_CONFIG_DIR": home}),
		Cwd:     filepath.Join(root, "ws"),
		Stdin:   stdin,
		Stdout:  out,
		Sleeper: sleeper.Sleep,
	}
	return &rig{env: env, receiver: receiver, out: out, sleeper: sleeper, root: root}
}

func (r *rig) events() (
	names []string,
) {
	r.receiver.mutex.Lock()
	defer r.receiver.mutex.Unlock()
	for _, body := range r.receiver.bodies {
		var decoded map[string]any
		if json.Unmarshal([]byte(body), &decoded) == nil {
			name, _ := decoded["hook_event_name"].(string)
			names = append(names, name)
		}
	}
	return names
}

func TestRunAnswersTheCliQueries(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "version", args: []string{"--version"}, want: "2.1.281 (Claude Code)\n"},
		{name: "plugin", args: []string{"plugin", "list"}, want: "[]\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, "steps:\n  - {do: sleep, ms: 1}\n", nil, strings.NewReader(""))
			r.env.Args = tc.args
			require.Equal(t, 0, Run(context.Background(), r.env))
			require.Equal(t, tc.want, r.out.String())
		})
	}
}

func TestRunFailsWithoutAScript(t *testing.T) {
	r := newRig(t, "steps:\n  - {do: sleep, ms: 1}\n", nil, strings.NewReader(""))
	r.env.Lookup = lookupOf(map[string]string{})
	require.Equal(t, 2, Run(context.Background(), r.env))
	require.Contains(t, r.out.String(), "no script selected")
}

func TestRunRefusesToResumeWhatItNeverSaw(t *testing.T) {
	r := newRig(t, "steps:\n  - {do: sleep, ms: 1}\n", []string{"--resume", "old-session"}, strings.NewReader(""))
	require.Equal(t, 1, Run(context.Background(), r.env))
	require.Contains(t, r.out.String(), "No conversation found with session ID: old-session")
	require.Empty(t, r.events())
}

func TestRunPlaysThePromptThenWaitsToBeKilled(t *testing.T) {
	steps := "steps:\n  - {do: slow-exit, ms: 300}\n  - {do: text, text: hello}\n  - {do: hang}\n"
	r := newRig(t, steps, []string{"--session-id", "sess-1", "--", "do", "it"}, strings.NewReader(""))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan int, 1)
	go func() { done <- Run(ctx, r.env) }()
	<-r.out.held
	cancel()
	require.Equal(t, 143, <-done)
	require.Equal(t, []string{"SessionStart", "UserPromptSubmit", "MessageDisplay", "SessionEnd"}, r.events())
	require.Equal(t, []int{25, 300}, r.sleeper.slept)
	require.Contains(t, r.out.String(), "claude ready")
}

func TestRunReadsFurtherPromptsFromTheTerminal(t *testing.T) {
	reader, writer := io.Pipe()
	r := newRig(t, "steps:\n  - {do: text, text: ok, stream: false}\n", []string{"--session-id", "sess-2"}, reader)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan int, 1)
	go func() { done <- Run(ctx, r.env) }()
	for _, line := range []string{"one\n", "\n", "two\n"} {
		_, err := io.WriteString(writer, line)
		require.NoError(t, err)
	}
	stops := 0
	for route := range r.receiver.seen {
		if route == "turn_stop" {
			stops++
		}
		if stops == 2 {
			break
		}
	}
	cancel()
	require.Equal(t, 143, <-done)
	require.NoError(t, writer.Close())
	require.Equal(t, 2, strings.Count(strings.Join(r.events(), " "), "UserPromptSubmit"))
}

func TestRunExitsWithTheScriptedCode(t *testing.T) {
	r := newRig(t, "steps:\n  - {do: exit, code: 3}\n", []string{"--", "go"}, strings.NewReader(""))
	require.Equal(t, 3, Run(context.Background(), r.env))
	require.NotContains(t, r.events(), "SessionEnd")
}

func TestRunRefusesToResumeASessionTheScriptLost(t *testing.T) {
	steps := "steps:\n  - {do: lose-session}\n"
	first := newRig(t, steps, []string{"--session-id", "keep", "--", "go"}, strings.NewReader(""))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() { done <- Run(ctx, first.env) }()
	for route := range first.receiver.seen {
		if route == "turn_stop" {
			break
		}
	}
	cancel()
	require.Equal(t, 143, <-done)
	second := first.env
	second.Args = []string{"--settings", first.env.Args[1], "--resume", "keep"}
	second.Stdout = newWatchedBuffer()
	require.Equal(t, 1, Run(context.Background(), second))
}

func TestRunReportsBrokenSettings(t *testing.T) {
	r := newRig(t, "steps:\n  - {do: sleep, ms: 1}\n", nil, strings.NewReader(""))
	r.env.Args = []string{"--settings", filepath.Join(r.root, "missing.json")}
	require.Equal(t, 2, Run(context.Background(), r.env))
	require.Contains(t, r.out.String(), "load hooks")
}
