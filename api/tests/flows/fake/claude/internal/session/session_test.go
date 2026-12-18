package session

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/emission"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/hook"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/host"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/mcp"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/rpc"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/terminal"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"
)

type hookReceiver struct {
	Mutex    sync.Mutex
	Routes   []string
	Bodies   []string
	Replies  map[string][]string
	fallback string
	Status   int
	Seen     chan string
}

func lookupOf(
	values map[string]string,
) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, found := values[key]
		return value, found
	}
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

func dig(
	t *testing.T,
	root any,
	path ...string,
) any {
	t.Helper()
	current := root
	for _, key := range path {
		switch typed := current.(type) {
		case map[string]any:
			current = typed[key]
		case []any:
			index, err := strconv.Atoi(key)
			require.NoError(t, err)
			require.Less(t, index, len(typed))
			current = typed[index]
		default:
			require.Failf(t, "cannot descend", "%q into %T", key, current)
		}
	}
	return current
}

func number(
	t *testing.T,
	value any,
) int {
	t.Helper()
	asFloat, ok := value.(float64)
	require.True(t, ok, "%v is not a number", value)
	return int(asFloat)
}

func words(
	t *testing.T,
	value any,
) string {
	t.Helper()
	asText, ok := value.(string)
	require.True(t, ok, "%v is not text", value)
	return asText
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

type received struct {
	Route string
	Body  map[string]any
}

func (r received) Event() string {
	if name, ok := r.Body["hook_event_name"].(string); ok {
		return name
	}
	return r.Route
}

type harness struct {
	t        *testing.T
	receiver *hookReceiver
	out      *WatchedBuffer
	sleeper  *RecordedSleeper
	cwd      string
	home     host.Home
	session  *Session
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

func newHarness(
	t *testing.T,
	scriptYAML string,
	servers rpc.MCPConfig,
	stdin string,
) *harness {
	t.Helper()
	parsed, err := script.Parse([]byte(scriptYAML))
	require.NoError(t, err)
	receiver := &hookReceiver{Replies: map[string][]string{}}
	server := httptest.NewServer(receiver)
	t.Cleanup(server.Close)
	hooks := hook.Hooks{}
	for event, route := range HookRoutes() {
		command := hook.Hook{Type: "http", URL: server.URL + "/hooks/" + route, Headers: map[string]string{"X-Crowbar-Runner-Token": "tok"}}
		hooks[event] = append(hooks[event], hook.Registration{Hook: command})
	}
	root := t.TempDir()
	cwd := filepath.Join(root, "ws")
	home, err := host.OpenHome(lookupOf(map[string]string{"CLAUDE_CONFIG_DIR": root}), filepath.Join(root, "script.yaml"))
	require.NoError(t, err)
	out := NewWatchedBuffer()
	screen := terminal.NewScreen(out)
	sleeper := &RecordedSleeper{}
	session := NewSession(emission.SessionConfig{
		ID: "11111111-2222-4333-8444-555555555555", Cwd: cwd, Home: home, Script: parsed,
		Emitter: emission.NewEmitter(hooks, screen), Screen: screen, Sleeper: sleeper.Sleep,
		Input: terminal.NewInput(strings.NewReader(stdin)), MCP: mcp.NewMCPClient(servers),
	})
	return &harness{t: t, receiver: receiver, out: out, sleeper: sleeper, cwd: cwd, home: home, session: session}
}

func (h *harness) Events() (
	names []string,
) {
	for _, item := range h.all() {
		names = append(names, item.Event())
	}
	return names
}

func (h *harness) all() (
	items []received,
) {
	h.receiver.Mutex.Lock()
	defer h.receiver.Mutex.Unlock()
	for index, body := range h.receiver.Bodies {
		var decoded map[string]any
		if json.Unmarshal([]byte(body), &decoded) != nil {
			decoded = map[string]any{"raw": body}
		}
		items = append(items, received{Route: filepath.Base(h.receiver.Routes[index]), Body: decoded})
	}
	return items
}

func (h *harness) named(
	event string,
) (
	bodies []map[string]any,
) {
	for _, item := range h.all() {
		if item.Event() == event {
			bodies = append(bodies, item.Body)
		}
	}
	return bodies
}

func (h *harness) queueReply(
	route string,
	replies ...string,
) {
	h.receiver.Replies[route] = replies
}

func TestSessionPlaysTheScriptThroughTheHookWire(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: text, text: hello}\n", nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "hi"))
	require.Equal(t, []string{"SessionStart", "UserPromptSubmit", "MessageDisplay", "Stop"}, h.Events())
	start, stop := h.named("SessionStart")[0], h.named("Stop")[0]
	require.Equal(t, "startup", start["source"])
	require.Equal(t, "hello", stop["last_assistant_message"])
	require.Equal(t, h.named("UserPromptSubmit")[0]["prompt_id"], stop["prompt_id"])
	require.Equal(t, filepath.Join(h.home.Dir, "projects", strings.ReplaceAll(h.cwd, "/", "-"), "11111111-2222-4333-8444-555555555555.jsonl"), stop["transcript_path"])
	require.True(t, h.home.HasSession(h.cwd, "11111111-2222-4333-8444-555555555555"))
}

func TestSessionStartReportsResume(t *testing.T) {
	tests := []struct {
		name  string
		begin func(*Session)
		want  string
	}{
		{name: "fresh", begin: func(s *Session) { s.Start(context.Background()) }, want: "startup"},
		{name: "resumed", begin: func(s *Session) { s.Resume(context.Background()) }, want: "resume"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, "steps:\n  - {do: sleep, ms: 1}\n", nil, "")
			tc.begin(h.session)
			require.Equal(t, tc.want, h.named("SessionStart")[0]["source"])
		})
	}
}

func TestSessionAnswersAQueuedMessageRidingTheStopHook(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: text, text: done}\n", nil, "")
	h.queueReply("turn_stop", `{"decision":"block","reason":"and then?"}`)
	require.NoError(t, h.session.Prompt(context.Background(), "first"))
	require.Len(t, h.named("Stop"), 2)
	prompts := h.named("UserPromptSubmit")
	require.Equal(t, "first", prompts[0]["prompt"])
	require.Equal(t, "and then?", prompts[1]["prompt"])
}

func TestSessionManualCompaction(t *testing.T) {
	for _, prompt := range []string{" /compact ", "/compact keep the tests"} {
		t.Run(prompt, func(t *testing.T) {
			h := newHarness(t, "steps:\n  - {do: text, text: nope}\n", nil, "")
			require.NoError(t, h.session.Prompt(context.Background(), prompt))
			require.Equal(t, []string{"SessionStart", "PreCompact", "PostCompact"}, h.Events())
			require.Equal(t, "manual", h.named("PreCompact")[0]["trigger"])
		})
	}
}

func TestSessionCloseEndsTheSessionAfterTheExitDelay(t *testing.T) {
	tests := []struct {
		name      string
		script    string
		wantSleep []int
	}{
		{name: "immediate", script: "steps:\n  - {do: sleep, ms: 1}\n", wantSleep: []int{1, 0}},
		{name: "slow exit", script: "steps:\n  - {do: slow-exit, ms: 300}\n", wantSleep: []int{300}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, tc.script, nil, "")
			require.NoError(t, h.session.Prompt(context.Background(), "go"))
			h.session.Close(context.Background())
			require.Equal(t, "SessionEnd", h.Events()[len(h.Events())-1])
			require.Equal(t, tc.wantSleep, h.sleeper.Slept[len(h.sleeper.Slept)-len(tc.wantSleep):])
		})
	}
}

func (h *harness) promptUntilHeld(
	text string,
) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- h.session.Prompt(ctx, text) }()
	select {
	case err := <-done:
		return err
	case <-h.out.Held:
		cancel()
		return <-done
	}
}

func TestSessionPlaysEveryRigScenario(t *testing.T) {
	files, err := filepath.Glob("../../../../../../../tools/docker/novnc-shell/agent/scenarios/*.json")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, file := range files {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".json"), func(t *testing.T) {
			raw, err := os.ReadFile(file)
			require.NoError(t, err)
			h := newHarness(t, string(raw), nil, "\n")
			err = h.promptUntilHeld("replay")
			var exit host.ExitError
			ended := err == nil || errors.Is(err, context.Canceled) || errors.As(err, &exit)
			require.True(t, ended, "%v", err)
			require.True(t, slices.Contains(h.Events(), "UserPromptSubmit"))
		})
	}
}

func TestSessionReceiptOverridesTheWordsTheHookCarries(t *testing.T) {
	tests := []struct {
		name       string
		receipt    string
		prompt     string
		wantPrompt []any
	}{
		{name: "words as typed", receipt: "{do: sleep, ms: 1}", prompt: "rename it", wantPrompt: []any{"rename it"}},
		{name: "overtaken by a draft", receipt: "{do: receipt, on: rename, prefix: half}", prompt: "rename it", wantPrompt: []any{"halfrename it"}},
		{name: "another prompt is untouched", receipt: "{do: receipt, on: rename, prefix: half}", prompt: "hello", wantPrompt: []any{"hello"}},
		{name: "no words echoed", receipt: "{do: receipt, blank: true}", prompt: "rename it", wantPrompt: []any{""}},
		{name: "no receipt", receipt: "{do: receipt, none: true}", prompt: "rename it"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, "steps:\n  - "+tc.receipt+"\n", nil, "")
			require.NoError(t, h.session.Prompt(context.Background(), tc.prompt))
			require.Equal(t, tc.wantPrompt, submittedPrompts(h))
			require.Len(t, h.named("Stop"), 1)
		})
	}
}

func submittedPrompts(
	h *harness,
) (
	got []any,
) {
	for _, body := range h.named("UserPromptSubmit") {
		got = append(got, body["prompt"])
	}
	return got
}

func TestSessionPlaysAStepOnlyForItsPrompt(t *testing.T) {
	tests := []struct {
		name       string
		prompt     string
		wantSleeps []int
	}{
		{name: "prompt that holds the condition", prompt: "count to ten", wantSleeps: []int{7}},
		{name: "prompt that lacks it", prompt: "say hi"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, "steps:\n  - {do: sleep, ms: 7, on: ten}\n", nil, "")
			require.NoError(t, h.session.Prompt(context.Background(), tc.prompt))
			require.Equal(t, tc.wantSleeps, h.sleeper.Slept)
		})
	}
}

func TestSessionDraftSurvivesTheTurnItWasLeftIn(t *testing.T) {
	h := newHarness(t, "composer: {ghost: run}\nsteps:\n  - {do: draft, text: half, caret_home: true, on: leave}\n", nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "leave a draft"))
	require.Equal(t, utter.Draft{Text: "half", CaretHome: true}, h.session.Drafted)
	require.Contains(t, h.out.String(), "\r\x1b[2K❯\u00a0half\x1b[4D")
	require.NoError(t, h.session.Prompt(context.Background(), "hello"))
	require.Equal(t, utter.Draft{}, h.session.Drafted)
}

func TestSessionJoiningHoldsOnlyAfterAJoinStepUntilTheNextPrompt(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: join, on: compact}\n", nil, "")
	require.False(t, h.session.Joining())
	require.NoError(t, h.session.Prompt(context.Background(), "compact now"))
	require.True(t, h.session.Joining())
	require.NoError(t, h.session.Prompt(context.Background(), "other"))
	require.False(t, h.session.Joining())
}

func TestSessionInterruptEndsTheRunningTurnWithoutAStop(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: hang}\n", nil, "")
	reader, writer := io.Pipe()
	t.Cleanup(func() { require.NoError(t, writer.Close()) })
	h.session.config.Input = terminal.NewComposerInput(reader)
	done := make(chan error, 1)
	go func() { done <- h.session.Prompt(context.Background(), "count to 600") }()
	<-h.out.Held
	_, err := io.WriteString(writer, "\x1b")
	require.NoError(t, err)
	require.NoError(t, <-done)
	require.Equal(t, []string{"SessionStart", "UserPromptSubmit"}, h.Events())
	require.Contains(t, h.out.String(), interruptNotice)
}

func TestSessionIgnoredPromptPlaysNoFurtherStep(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: ignore, on: nobody}\n  - {do: text, text: hello}\n", nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "are you there nobody"))
	require.Equal(t, []string{"SessionStart", "UserPromptSubmit"}, h.Events())
}

func TestSessionIdleEscapeDoesNotInterruptTheNextTurn(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: text, text: hello}\n", nil, "")
	reader, writer := io.Pipe()
	t.Cleanup(func() { require.NoError(t, writer.Close()) })
	input := terminal.NewComposerInput(reader)
	h.session.config.Input = input
	_, err := io.WriteString(writer, "\x1b")
	require.NoError(t, err)
	require.Eventually(t, func() bool { return len(input.Interrupts()) == 1 }, time.Second, time.Millisecond)
	require.NoError(t, h.session.Prompt(context.Background(), "hi"))
	require.Contains(t, h.Events(), "Stop")
	require.NotContains(t, h.out.String(), interruptNotice)
}
