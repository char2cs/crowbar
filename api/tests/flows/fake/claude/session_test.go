package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

type recordedSleeper struct {
	mutex sync.Mutex
	slept []int
}

func (s *recordedSleeper) Sleep(
	_ context.Context,
	ms int,
) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.slept = append(s.slept, ms)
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

type watchedBuffer struct {
	mutex sync.Mutex
	text  strings.Builder
	held  chan struct{}
	once  sync.Once
}

func newWatchedBuffer() *watchedBuffer {
	return &watchedBuffer{held: make(chan struct{})}
}

func (b *watchedBuffer) Write(
	data []byte,
) (
	int,
	error,
) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.text.Write(data)
	if strings.Contains(b.text.String(), holdNotice) {
		b.once.Do(func() { close(b.held) })
	}
	return len(data), nil
}

func (b *watchedBuffer) String() string {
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
	out      *watchedBuffer
	sleeper  *recordedSleeper
	cwd      string
	home     Home
	session  *Session
}

func hookRoutes() map[string]string {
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
	servers MCPConfig,
	stdin string,
) *harness {
	t.Helper()
	parsed, err := script.Parse([]byte(scriptYAML))
	require.NoError(t, err)
	receiver := &hookReceiver{replies: map[string][]string{}}
	server := httptest.NewServer(receiver)
	t.Cleanup(server.Close)
	hooks := Hooks{}
	for event, route := range hookRoutes() {
		hook := Hook{Type: "http", URL: server.URL + "/hooks/" + route, Headers: map[string]string{"X-Crowbar-Runner-Token": "tok"}}
		hooks[event] = append(hooks[event], Registration{Hook: hook})
	}
	root := t.TempDir()
	cwd := filepath.Join(root, "ws")
	home, err := OpenHome(lookupOf(map[string]string{"CLAUDE_CONFIG_DIR": root}), filepath.Join(root, "script.yaml"))
	require.NoError(t, err)
	out := newWatchedBuffer()
	screen := NewScreen(out)
	sleeper := &recordedSleeper{}
	session := NewSession(SessionConfig{
		ID: "11111111-2222-4333-8444-555555555555", Cwd: cwd, Home: home, Script: parsed,
		Emitter: NewEmitter(hooks, screen), Screen: screen, Sleeper: sleeper.Sleep,
		Input: NewInput(strings.NewReader(stdin)), MCP: NewMCPClient(servers),
	})
	return &harness{t: t, receiver: receiver, out: out, sleeper: sleeper, cwd: cwd, home: home, session: session}
}

func (h *harness) events() (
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
	h.receiver.mutex.Lock()
	defer h.receiver.mutex.Unlock()
	for index, body := range h.receiver.bodies {
		var decoded map[string]any
		if json.Unmarshal([]byte(body), &decoded) != nil {
			decoded = map[string]any{"raw": body}
		}
		items = append(items, received{Route: filepath.Base(h.receiver.routes[index]), Body: decoded})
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
	h.receiver.replies[route] = replies
}

func TestSessionPlaysTheScriptThroughTheHookWire(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: text, text: hello}\n", nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "hi"))
	require.Equal(t, []string{"SessionStart", "UserPromptSubmit", "MessageDisplay", "Stop"}, h.events())
	start, stop := h.named("SessionStart")[0], h.named("Stop")[0]
	require.Equal(t, "startup", start["source"])
	require.Equal(t, "hello", stop["last_assistant_message"])
	require.Equal(t, h.named("UserPromptSubmit")[0]["prompt_id"], stop["prompt_id"])
	require.Equal(t, filepath.Join(h.home.dir, "projects", strings.ReplaceAll(h.cwd, "/", "-"), "11111111-2222-4333-8444-555555555555.jsonl"), stop["transcript_path"])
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
	h := newHarness(t, "steps:\n  - {do: text, text: nope}\n", nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), " /compact "))
	require.Equal(t, []string{"SessionStart", "PreCompact", "PostCompact"}, h.events())
	require.Equal(t, "manual", h.named("PreCompact")[0]["trigger"])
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
			require.Equal(t, "SessionEnd", h.events()[len(h.events())-1])
			require.Equal(t, tc.wantSleep, h.sleeper.slept[len(h.sleeper.slept)-len(tc.wantSleep):])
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
	case <-h.out.held:
		cancel()
		return <-done
	}
}

func TestSessionPlaysEveryRigScenario(t *testing.T) {
	files, err := filepath.Glob("../../../../../tools/docker/novnc-shell/agent/scenarios/*.json")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, file := range files {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".json"), func(t *testing.T) {
			raw, err := os.ReadFile(file)
			require.NoError(t, err)
			h := newHarness(t, string(raw), nil, "\n")
			err = h.promptUntilHeld("replay")
			var exit ExitError
			ended := err == nil || errors.Is(err, context.Canceled) || errors.As(err, &exit)
			require.True(t, ended, "%v", err)
			require.True(t, slices.Contains(h.events(), "UserPromptSubmit"))
		})
	}
}
