package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/host"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/session"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/terminal"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"
	"github.com/stretchr/testify/require"
)

const holdNotice = "[holding: this turn runs until it is stopped]"

type RecordedSleeper struct {
	mutex sync.Mutex
	Slept []int
}

func (s *RecordedSleeper) Sleep(
	_ context.Context,
	ms int,
) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.Slept = append(s.Slept, ms)
}

type WatchedBuffer struct {
	mutex sync.Mutex
	text  strings.Builder
	Held  chan struct{}
	once  sync.Once
}

func NewWatchedBuffer() *WatchedBuffer {
	return &WatchedBuffer{Held: make(chan struct{})}
}

func (b *WatchedBuffer) Write(
	data []byte,
) (
	int,
	error,
) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.text.Write(data)
	if strings.Contains(b.text.String(), holdNotice) {
		b.once.Do(func() { close(b.Held) })
	}
	return len(data), nil
}

func (b *WatchedBuffer) String() string {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.text.String()
}

func HookRoutes() map[string]string {
	return map[string]string{
		"SessionStart": "session_start", "SessionEnd": "session_end", "UserPromptSubmit": "user_prompt",
		"Stop": "turn_stop", "StopFailure": "turn_failed", "MessageDisplay": "message_delta",
		"PreToolUse": "tool_pre", "PostToolUse": "tool_post", "PostToolUseFailure": "tool_fail",
		"SubagentStart": "subagent_pre", "SubagentStop": "subagent_post", "TaskCreated": "plan_step",
		"TaskCompleted": "plan_step", "PermissionRequest": "permission", "Elicitation": "elicitation",
		"PreCompact": "compact_pre", "PostCompact": "compact_post", "statusLine": "telemetry",
	}
}

type hookReceiver struct {
	Mutex    sync.Mutex
	Routes   []string
	Bodies   []string
	Replies  map[string][]string
	fallback string
	Status   int
	Seen     chan string
}

func (r *hookReceiver) ServeHTTP(
	w http.ResponseWriter,
	req *http.Request,
) {
	raw, _ := io.ReadAll(req.Body)
	r.Mutex.Lock()
	route := path.Base(req.URL.Path)
	r.Routes = append(r.Routes, req.URL.Path)
	r.Bodies = append(r.Bodies, string(raw))
	reply := r.fallback
	if queued := r.Replies[route]; len(queued) > 0 {
		reply = queued[0]
		r.Replies[route] = queued[1:]
	}
	r.Mutex.Unlock()
	if r.Seen != nil {
		r.Seen <- route
	}
	if r.Status != 0 {
		w.WriteHeader(r.Status)
	}
	_, _ = w.Write([]byte(reply))
}

type rig struct {
	env      host.Environment
	receiver *hookReceiver
	out      *WatchedBuffer
	sleeper  *RecordedSleeper
	root     string
}

func newRig(
	t *testing.T,
	scriptYAML string,
	args []string,
	stdin io.Reader,
) *rig {
	t.Helper()
	receiver := &hookReceiver{Replies: map[string][]string{}, Seen: make(chan string, 64)}
	server := httptest.NewServer(receiver)
	t.Cleanup(server.Close)
	root := t.TempDir()
	scriptPath := filepath.Join(root, "script.yaml")
	require.NoError(t, os.WriteFile(scriptPath, []byte(scriptYAML), 0o600))
	home := filepath.Join(root, "home")
	require.NoError(t, os.MkdirAll(home, 0o700))
	registrations := map[string][]map[string]any{}
	for event, route := range HookRoutes() {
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
	out := NewWatchedBuffer()
	sleeper := &RecordedSleeper{}
	env := host.Environment{
		Args:    append([]string{"--settings", settingsPath}, args...),
		Lookup:  lookupOf(map[string]string{"CROWBAR_FAKE_SCRIPT": scriptPath, "CLAUDE_CONFIG_DIR": home}),
		Cwd:     filepath.Join(root, "ws"),
		Stdin:   stdin,
		Stdout:  out,
		Sleeper: sleeper.Sleep,
	}
	return &rig{env: env, receiver: receiver, out: out, sleeper: sleeper, root: root}
}

func (r *rig) Events() (
	names []string,
) {
	r.receiver.Mutex.Lock()
	defer r.receiver.Mutex.Unlock()
	for _, body := range r.receiver.Bodies {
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
	require.Empty(t, r.Events())
}

func TestRunPlaysThePromptThenWaitsToBeKilled(t *testing.T) {
	steps := "steps:\n  - {do: slow-exit, ms: 300}\n  - {do: text, text: hello}\n  - {do: hang}\n"
	r := newRig(t, steps, []string{"--session-id", "sess-1", "--", "do", "it"}, strings.NewReader(""))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan int, 1)
	go func() { done <- Run(ctx, r.env) }()
	<-r.out.Held
	cancel()
	require.Equal(t, 143, <-done)
	require.Equal(t, []string{"SessionStart", "UserPromptSubmit", "MessageDisplay", "SessionEnd"}, r.Events())
	require.Equal(t, []int{25, 300}, r.sleeper.Slept)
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
	for route := range r.receiver.Seen {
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
	require.Equal(t, 2, strings.Count(strings.Join(r.Events(), " "), "UserPromptSubmit"))
}

func TestRunExitsWithTheScriptedCode(t *testing.T) {
	r := newRig(t, "steps:\n  - {do: exit, code: 3}\n", []string{"--", "go"}, strings.NewReader(""))
	require.Equal(t, 3, Run(context.Background(), r.env))
	require.NotContains(t, r.Events(), "SessionEnd")
}

func TestRunRefusesToResumeASessionTheScriptLost(t *testing.T) {
	steps := "steps:\n  - {do: lose-session}\n"
	first := newRig(t, steps, []string{"--session-id", "keep", "--", "go"}, strings.NewReader(""))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() { done <- Run(ctx, first.env) }()
	for route := range first.receiver.Seen {
		if route == "turn_stop" {
			break
		}
	}
	cancel()
	require.Equal(t, 143, <-done)
	second := first.env
	second.Args = []string{"--settings", first.env.Args[1], "--resume", "keep"}
	second.Stdout = NewWatchedBuffer()
	require.Equal(t, 1, Run(context.Background(), second))
}

func TestRunReportsBrokenSettings(t *testing.T) {
	r := newRig(t, "steps:\n  - {do: sleep, ms: 1}\n", nil, strings.NewReader(""))
	r.env.Args = []string{"--settings", filepath.Join(r.root, "missing.json")}
	require.Equal(t, 2, Run(context.Background(), r.env))
	require.Contains(t, r.out.String(), "load hooks")
}

func TestPaintComposer(t *testing.T) {
	tests := []struct {
		name  string
		ghost string
		draft utter.Draft
		want  string
	}{
		{name: "empty box", want: "\r\x1b[2K❯\u00a0"},
		{name: "draft with the cursor after it", draft: utter.Draft{Text: "half"}, want: "\r\x1b[2K❯\u00a0half"},
		{name: "draft behind the cursor", draft: utter.Draft{Text: "half", CaretHome: true}, want: "\r\x1b[2K❯\u00a0half\x1b[4D"},
		{name: "faint suggestion", ghost: "run", want: "\r\x1b[2K❯\u00a0\x1b[2mrun\x1b[0m\x1b[3D"},
		{name: "a draft hides the suggestion", ghost: "run", draft: utter.Draft{Text: "half"}, want: "\r\x1b[2K❯\u00a0half"},
		{name: "wide draft behind the cursor", draft: utter.Draft{Text: "日本", CaretHome: true}, want: "\r\x1b[2K❯\u00a0日本\x1b[4D"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			terminal.PaintComposer(terminal.NewScreen(&out), tc.ghost, tc.draft)
			require.Equal(t, tc.want, out.String())
		})
	}
}

func TestRepaint(t *testing.T) {
	tests := []struct {
		name    string
		typing  *script.Composer
		drafted utter.Draft
		want    string
	}{
		{name: "no composer paints nothing"},
		{name: "the box is empty again", typing: &script.Composer{}, want: "\r\x1b[2K❯\u00a0"},
		{name: "the suggestion stays", typing: &script.Composer{Ghost: "run"}, want: "\r\x1b[2K❯\u00a0\x1b[2mrun\x1b[0m\x1b[3D"},
		{name: "a draft the user left stays", typing: &script.Composer{}, drafted: utter.Draft{Text: "half"}, want: "\r\x1b[2K❯\u00a0half"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			repaint(terminal.NewScreen(&out), Launch{Session: &session.Session{Drafted: tc.drafted}, Typing: tc.typing})
			require.Equal(t, tc.want, out.String())
		})
	}
}
