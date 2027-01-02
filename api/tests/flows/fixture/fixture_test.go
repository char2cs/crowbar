package fixture_test

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/require"

	fixture "github.com/char2cs/crowbar/api/tests/flows/fixture"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"
	"github.com/char2cs/crowbar/api/tests/flows/fake/mcp"
	"github.com/char2cs/crowbar/api/tests/flows/fake/mcp/rpc"
)

const (
	fakeClaude   = "../fake/claude"
	playDeadline = 30 * time.Second
	killedStatus = 143
	prompt       = "do the thing"
	channelSize  = 256
	dirMode      = 0o700
	fileMode     = 0o600
)

func hookEvents() []string {
	return []string{
		"SessionStart", "SessionEnd", "UserPromptSubmit", "Stop", "StopFailure", "MessageDisplay",
		"PreToolUse", "PostToolUse", "PostToolUseFailure", "SubagentStart", "SubagentStop",
		"TaskCreated", "TaskCompleted", "PermissionRequest", "PreCompact", "PostCompact",
	}
}

func TestMissing(t *testing.T) {
	hang := "variants: [provider-hang]\n"
	tests := []struct {
		name     string
		fixtures fstest.MapFS
		body     string
		want     []string
	}{
		{
			name:     "all present",
			fixtures: fstest.MapFS{"providers/known.yaml": {}, "spaces/main/README.md": {}},
			body:     given("space: main", "provider: known"),
		},
		{name: "unknown provider", body: given("provider: claude-nope"), want: []string{"UF-THR-01: provider claude-nope"}},
		{name: "unknown space", body: given("space: nope"), want: []string{"UF-THR-01: space nope"}},
		{name: "hang variant needs the hang fixture", body: hang + given("provider: known"), fixtures: fstest.MapFS{"providers/known.yaml": {}}, want: []string{"UF-THR-01: provider hang"}},
		{name: "hang variant covered", body: hang + given("provider: known"), fixtures: fstest.MapFS{"providers/known.yaml": {}, "providers/hang.yaml": {}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			scenarios := fstest.MapFS{"THR/UF-THR-01.yaml": {Data: []byte(tc.body)}}
			got, err := fixture.Missing(tc.fixtures, scenarios)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func given(
	entries ...string,
) string {
	body := "id: UF-THR-01\nsurfaces: [shell]\ngiven:\n"
	for _, entry := range entries {
		body += "  - " + entry + "\n"
	}
	return body + "when:\n  - key: enter\nthen:\n  - stream: turn.finished\n"
}

func TestMissingRejectsAnUnreadableScenario(t *testing.T) {
	scenarios := fstest.MapFS{"THR/UF-THR-01.yaml": {Data: []byte("given: [")}}
	_, err := fixture.Missing(fstest.MapFS{}, scenarios)
	require.Error(t, err)
}

func TestEveryProviderFixtureLoads(t *testing.T) {
	names, err := fs.Glob(os.DirFS("."), fixture.ProviderScript("*"))
	require.NoError(t, err)
	require.NotEmpty(t, names)
	for _, name := range names {
		t.Run(path.Base(name), func(t *testing.T) {
			_, loadErr := fake.Load(os.DirFS("."), name)
			require.NoError(t, loadErr)
		})
	}
}

func TestEverySpaceFixtureHoldsFiles(t *testing.T) {
	spaces, err := fs.ReadDir(os.DirFS("."), fixture.SpacesDir)
	require.NoError(t, err)
	require.NotEmpty(t, spaces)
	for _, space := range spaces {
		t.Run(space.Name(), func(t *testing.T) {
			files, readErr := fs.Glob(os.DirFS("."), path.Join(fixture.SpaceDir(space.Name()), "*"))
			require.NoError(t, readErr)
			require.NotEmpty(t, files)
		})
	}
}

type play struct {
	hooks   chan string
	lines   chan string
	stdin   io.WriteCloser
	command *exec.Cmd
	cwd     string
	seen    []string
}

func (p *play) nextHook(
	ctx context.Context,
) (
	event string,
	ok bool,
) {
	select {
	case event = <-p.hooks:
		return event, true
	case <-ctx.Done():
		return "", false
	}
}

func (p *play) nextLine(
	ctx context.Context,
) (
	line string,
	ok bool,
) {
	select {
	case line, ok = <-p.lines:
		return line, ok
	case <-ctx.Done():
		return "", false
	}
}

func (p *play) awaitHook(
	ctx context.Context,
	t *testing.T,
	event string,
) {
	t.Helper()
	for {
		got, ok := p.nextHook(ctx)
		require.True(t, ok, "waiting for %s, saw %v", event, p.seen)
		p.seen = append(p.seen, got)
		if got == event {
			return
		}
	}
}

func (p *play) awaitLine(
	ctx context.Context,
	t *testing.T,
	text string,
) {
	t.Helper()
	for {
		got, ok := p.nextLine(ctx)
		require.True(t, ok, "waiting for %q", text)
		if strings.Contains(got, text) {
			return
		}
	}
}

func (p *play) finish(
	t *testing.T,
) int {
	t.Helper()
	require.NoError(t, p.stdin.Close())
	err := p.command.Wait()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode()
	}
	return 0
}

func (p *play) terminate(
	t *testing.T,
) int {
	t.Helper()
	require.NoError(t, p.command.Process.Signal(syscall.SIGTERM))
	return p.finish(t)
}

func buildFake(
	t *testing.T,
) string {
	t.Helper()
	compiler, err := exec.LookPath("go")
	require.NoError(t, err)
	binary := filepath.Join(t.TempDir(), "fake-claude")
	output, err := exec.CommandContext(t.Context(), compiler, "build", "-o", binary, fakeClaude).CombinedOutput()
	require.NoError(t, err, string(output))
	return binary
}

func recorder(
	hooks chan string,
	blocked string,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		var body struct {
			Event string `json:"hook_event_name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		hooks <- body.Event
		if body.Event == blocked {
			<-r.Context().Done()
		}
	}
}

func hookServer(
	t *testing.T,
	blocked string,
) (
	hooks chan string,
	settings []byte,
) {
	t.Helper()
	hooks = make(chan string, channelSize)
	server := httptest.NewServer(recorder(hooks, blocked))
	t.Cleanup(server.Close)
	registrations := map[string][]map[string]any{}
	for _, event := range hookEvents() {
		registrations[event] = []map[string]any{{"hooks": []map[string]any{{"type": "http", "url": server.URL + "/" + event}}}}
	}
	settings, err := json.Marshal(map[string]any{"hooks": registrations})
	require.NoError(t, err)
	return hooks, settings
}

func start(
	ctx context.Context,
	t *testing.T,
	binary string,
	name string,
	blocked string,
	text string,
) *play {
	t.Helper()
	root := t.TempDir()
	cwd := filepath.Join(root, "ws")
	require.NoError(t, os.MkdirAll(cwd, dirMode))
	require.NoError(t, os.MkdirAll(filepath.Join(root, "home"), dirMode))
	body, err := os.ReadFile(filepath.FromSlash(fixture.ProviderScript(name)))
	require.NoError(t, err)
	scriptPath := filepath.Join(root, "script.yaml")
	require.NoError(t, os.WriteFile(scriptPath, body, fileMode))
	hooks, document := hookServer(t, blocked)
	settings := filepath.Join(root, "settings.json")
	require.NoError(t, os.WriteFile(settings, document, fileMode))
	command := exec.CommandContext(ctx, binary, "--settings", settings, "--session-id", "fixture-session", "--", text)
	command.Dir = cwd
	command.Env = append(os.Environ(), "CROWBAR_FAKE_SCRIPT="+scriptPath, "CLAUDE_CONFIG_DIR="+filepath.Join(root, "home"))
	return launch(t, command, hooks, cwd)
}

const (
	statusQuery  = "\x1b[5n"
	statusReport = "\x1b[?0n"
)

type answering struct {
	keys     io.Writer
	shown    []byte
	answered int
}

func (a *answering) Write(
	data []byte,
) (
	int,
	error,
) {
	a.shown = append(a.shown, data...)
	for ; a.answered < bytes.Count(a.shown, []byte(statusQuery)); a.answered++ {
		if _, err := io.WriteString(a.keys, statusReport); err != nil {
			return 0, err
		}
	}
	return len(data), nil
}

func launch(
	t *testing.T,
	command *exec.Cmd,
	hooks chan string,
	cwd string,
) *play {
	t.Helper()
	stdin, err := command.StdinPipe()
	require.NoError(t, err)
	stdout, err := command.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, command.Start())
	lines := make(chan string, channelSize)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(io.TeeReader(stdout, &answering{keys: stdin}))
		for scanner.Scan() {
			lines <- scanner.Text()
		}
	}()
	return &play{hooks: hooks, lines: lines, stdin: stdin, command: command, cwd: cwd}
}

func deadline(
	t *testing.T,
) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), playDeadline)
	t.Cleanup(cancel)
	return ctx
}

func TestProviderFixturesPlayOnTheFakeClaude(t *testing.T) {
	binary := buildFake(t)
	tests := []struct {
		name    string
		until   string
		blocked string
		text    string
		want    []string
		absent  string
	}{
		{name: "claude-echo", until: "Stop", want: []string{"SessionStart", "UserPromptSubmit", "MessageDisplay", "Stop"}},
		{name: "claude-long", text: "count to ten", until: "MessageDisplay", want: []string{"UserPromptSubmit", "MessageDisplay"}, absent: "Stop"},
		{name: "claude-telemetry", until: "Stop", want: []string{"MessageDisplay"}},
		{name: "claude-compact", until: "Stop", want: []string{"PreCompact", "PostCompact"}},
		{name: "claude-fail", until: "StopFailure", want: []string{"UserPromptSubmit", "StopFailure"}, absent: "Stop"},
		{name: "claude-shell", text: "start a background server", until: "Stop", want: []string{"PreToolUse", "PostToolUse", "MessageDisplay"}},
		{name: "claude-subagent", until: "Stop", want: []string{"SubagentStart", "SubagentStop"}},
		{name: "claude-output", until: "Stop", want: []string{"PreToolUse", "PostToolUse", "MessageDisplay"}},
		{name: "claude-narrate", text: "say one, work, say two", until: "Stop", want: []string{"PreToolUse", "PostToolUse", "MessageDisplay"}},
		{name: "claude-tool", until: "Stop", want: []string{"PostToolUseFailure", "PreToolUse", "PostToolUse"}},
		{name: "claude-mcp-tool", until: "Stop", want: []string{"PreToolUse", "PostToolUse", "MessageDisplay"}},
		{name: "claude-git-tool", until: "Stop", want: []string{"PostToolUseFailure", "MessageDisplay"}},
		{name: "claude-branch-out", until: "Stop", want: []string{"PostToolUseFailure", "MessageDisplay"}},
		{name: "claude-read-above", text: "read the chats above", until: "Stop", want: []string{"PostToolUseFailure", "MessageDisplay"}},
		{name: "claude-context", until: "Stop", want: []string{"PostToolUseFailure", "MessageDisplay"}},
		{name: "claude-review", until: "Stop", want: []string{"PostToolUseFailure", "MessageDisplay"}},
		{name: "claude-review-wait", until: "Stop", want: []string{"PostToolUseFailure", "MessageDisplay"}},
		{name: "claude-page", text: "open the page", until: "Stop", want: []string{"PostToolUseFailure", "MessageDisplay"}},
		{name: "claude-browser", until: "Stop", want: []string{"PostToolUseFailure", "MessageDisplay"}},
		{name: "claude-ask", until: "PermissionRequest", blocked: "PermissionRequest", want: []string{"UserPromptSubmit", "PermissionRequest"}, absent: "Stop"},
		{name: "claude-subagent-ask", text: "review the diff", until: "PermissionRequest", blocked: "PermissionRequest", want: []string{"SubagentStart", "PermissionRequest"}, absent: "Stop"},
		{name: "claude-plan", until: "Stop", want: []string{"TaskCreated", "TaskCompleted", "PostToolUse"}},
		{name: "hang", until: "UserPromptSubmit", want: []string{"UserPromptSubmit"}, absent: "Stop"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := deadline(t)
			p := start(ctx, t, binary, tc.name, tc.blocked, cmp.Or(tc.text, prompt))
			p.awaitHook(ctx, t, tc.until)
			require.Equal(t, killedStatus, p.terminate(t))
			require.Subset(t, p.seen, tc.want)
			require.NotContains(t, p.seen, tc.absent)
		})
	}
}

func TestClaudeToolWritesTheReadme(t *testing.T) {
	ctx := deadline(t)
	p := start(ctx, t, buildFake(t), "claude-tool", "", prompt)
	p.awaitHook(ctx, t, "Stop")
	require.Equal(t, killedStatus, p.terminate(t))
	written, err := os.ReadFile(filepath.Join(p.cwd, "README.md"))
	require.NoError(t, err)
	require.Equal(t, "# Readme\n", string(written))
}

func TestClaudeTrustWaitsForTheAnswer(t *testing.T) {
	ctx := deadline(t)
	p := start(ctx, t, buildFake(t), "claude-trust", "", prompt)
	p.awaitLine(ctx, t, "I trust this folder")
	_, err := io.WriteString(p.stdin, "\n")
	require.NoError(t, err)
	p.awaitLine(ctx, t, "trusted")
	p.awaitHook(ctx, t, "Stop")
	require.Equal(t, killedStatus, p.terminate(t))
}

func TestProviderFixturesPlayOnTheFakeCodex(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{name: "codex", want: "you said: " + prompt},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, echoed(t, serveCodex(t, tc.name)))
		})
	}
}

func instant(
	context.Context,
	int,
) error {
	return nil
}

func serveCodex(
	t *testing.T,
	name string,
) io.Reader {
	t.Helper()
	plan, err := fake.Load(os.DirFS("."), fixture.ProviderScript(name))
	require.NoError(t, err)
	server, err := codex.New(plan, instant, port.Sequence("id"), port.NewFileSessions(t.TempDir()), mcp.NewMCPClient(rpc.MCPConfig{}))
	require.NoError(t, err)
	inReader, inWriter := io.Pipe()
	outReader, outWriter := io.Pipe()
	t.Cleanup(func() { _ = inWriter.Close() })
	ctx := deadline(t)
	go func() {
		_ = server.Serve(ctx, inReader, outWriter)
		_ = outWriter.Close()
	}()
	go requestTurn(inWriter)
	return outReader
}

func requestTurn(
	in io.Writer,
) {
	input := []any{map[string]any{"type": "text", "text": prompt}}
	requests := []struct {
		method string
		params map[string]any
	}{
		{"initialize", map[string]any{}},
		{"thread/start", map[string]any{"cwd": "/work"}},
		{"turn/start", map[string]any{"threadId": "id-1", "input": input}},
	}
	for id, request := range requests {
		line, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id + 1, "method": request.method, "params": request.params})
		if err != nil {
			return
		}
		if _, err = io.WriteString(in, string(line)+"\n"); err != nil {
			return
		}
	}
}

func echoed(
	t *testing.T,
	out io.Reader,
) string {
	t.Helper()
	var text strings.Builder
	scanner := bufio.NewScanner(out)
	for scanner.Scan() {
		var frame struct {
			Method string `json:"method"`
			Params struct {
				Delta string `json:"delta"`
			} `json:"params"`
		}
		require.NoError(t, json.Unmarshal(scanner.Bytes(), &frame))
		text.WriteString(frame.Params.Delta)
		if frame.Method == "turn/completed" {
			break
		}
	}
	return text.String()
}
