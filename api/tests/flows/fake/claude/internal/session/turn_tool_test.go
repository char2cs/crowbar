package session

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/rpc"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/inquiry"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	ReplyJSON   = "json"
	replyEvents = "events"
)

type mcpMessage struct {
	ID     *int           `json:"id"`
	Method string         `json:"method"`
	Params map[string]any `json:"params"`
}

type mcpFake struct {
	t        *testing.T
	mutex    sync.Mutex
	methods  []string
	sessions []string
	tokens   []string
	Args     []map[string]any
	tools    []string
	style    string
}

func (f *mcpFake) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {
	var message mcpMessage
	assert.NoError(f.t, json.NewDecoder(r.Body).Decode(&message))
	f.note(r, message)
	if message.ID == nil {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	w.Header().Set("Mcp-Session-Id", "sess-1")
	body := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,%s}`, *message.ID, f.outcome(message))
	if f.style == replyEvents {
		w.Header().Set("Content-Type", "text/event-stream")
		body = "event: message\ndata: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/progress\"}\n\ndata: " + body + "\n\n"
	}
	_, err := fmt.Fprint(w, body)
	assert.NoError(f.t, err)
}

func (f *mcpFake) note(
	r *http.Request,
	message mcpMessage,
) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.methods = append(f.methods, message.Method)
	f.sessions = append(f.sessions, r.Header.Get("Mcp-Session-Id"))
	f.tokens = append(f.tokens, r.Header.Get("Authorization"))
	if arguments, ok := message.Params["arguments"].(map[string]any); ok {
		f.Args = append(f.Args, arguments)
	}
}

func (f *mcpFake) outcome(
	message mcpMessage,
) string {
	switch {
	case message.Method == "tools/list":
		return `"result":{"tools":[` + f.listing() + `]}`
	case message.Params["name"] == "explode":
		return `"error":{"code":-32000,"message":"boom"}`
	case message.Method == "tools/call":
		return `"result":{"content":[{"type":"text","text":"done"}]}`
	}
	return `"result":{}`
}

func (f *mcpFake) listing() string {
	names := make([]string, 0, len(f.tools))
	for _, name := range f.tools {
		names = append(names, fmt.Sprintf(`{"name":%q}`, name))
	}
	return strings.Join(names, ",")
}

func NewMCPFake(
	t *testing.T,
	style string,
	tools ...string,
) (
	fake *mcpFake,
	server *httptest.Server,
) {
	t.Helper()
	fake = &mcpFake{t: t, tools: tools, style: style}
	server = httptest.NewServer(fake)
	t.Cleanup(server.Close)
	return fake, server
}

func TestTurnToolOutcomes(t *testing.T) {
	denyTool := `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny"}}`
	denyAsk := `{"hookSpecificOutput":{"hookEventName":"PermissionRequest","decision":{"behavior":"deny"}}}`
	tests := []struct {
		name       string
		steps      string
		replies    map[string]string
		wantEvents []string
		check      func(*testing.T, *harness)
	}{
		{
			name:       "completes with the default result and pause",
			steps:      "steps:\n  - {do: tool, name: Read, kind: read, target: src/a.ts, id: t1}\n",
			wantEvents: []string{"PreToolUse", "PostToolUse"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				pre, post := h.named("PreToolUse")[0], h.named("PostToolUse")[0]
				require.Equal(t, map[string]any{"file_path": "src/a.ts"}, pre["tool_input"])
				require.Equal(t, "t1", post["tool_use_id"])
				require.Equal(t, "ok", post["tool_response"])
				require.Equal(t, 40, number(t, post["duration_ms"]))
			},
		},
		{
			name:       "fail reports a tool failure",
			steps:      "steps:\n  - {do: tool, name: Bash, kind: execute, target: ls, status: fail, error: timeout, ms: 9}\n",
			wantEvents: []string{"PreToolUse", "PostToolUseFailure"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				failure := h.named("PostToolUseFailure")[0]
				require.Equal(t, "timeout", failure["error"])
				require.Equal(t, false, failure["is_interrupt"])
				require.Equal(t, 9, number(t, failure["duration_ms"]))
			},
		},
		{
			name:       "interrupted is a failure flagged as an interrupt",
			steps:      "steps:\n  - {do: tool, name: Bash, kind: execute, target: ls, status: interrupted}\n",
			wantEvents: []string{"PreToolUse", "PostToolUseFailure"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				require.Equal(t, true, h.named("PostToolUseFailure")[0]["is_interrupt"])
				require.Equal(t, "failed", h.named("PostToolUseFailure")[0]["error"])
			},
		},
		{
			name:       "open never finishes",
			steps:      "steps:\n  - {do: tool, name: Bash, kind: execute, target: ls, status: open}\n",
			wantEvents: []string{"PreToolUse"},
		},
		{
			name:       "a tool refused before it runs",
			steps:      "steps:\n  - {do: tool, name: Write, kind: edit, target: a.txt, edit_after: x}\n",
			replies:    map[string]string{"tool_pre": denyTool},
			wantEvents: []string{"PreToolUse"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				require.NoFileExists(t, filepath.Join(h.cwd, "a.txt"))
				require.Contains(t, h.out.String(), "denied before running")
			},
		},
		{
			name:       "a tool whose permission is denied",
			steps:      "steps:\n  - do: tool\n    name: Edit\n    kind: edit\n    target: a.txt\n    ask: {message: Allow edit}\n",
			replies:    map[string]string{"permission": denyAsk},
			wantEvents: []string{"PreToolUse", "PermissionRequest"},
		},
		{
			name:       "a tool whose permission is granted runs",
			steps:      "steps:\n  - do: tool\n    name: Edit\n    kind: edit\n    target: a.txt\n    ask: {message: Allow edit}\n",
			wantEvents: []string{"PreToolUse", "PermissionRequest", "PostToolUse"},
		},
		{
			name:       "an mcp tool is named after its server",
			steps:      "steps:\n  - {do: tool, name: shout, mcp_server: echo, mcp_tool: shout, input: {text: hi}}\n",
			wantEvents: []string{"PreToolUse", "PostToolUse"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				pre := h.named("PreToolUse")[0]
				require.Equal(t, "mcp__echo__shout", pre["tool_name"])
				require.Equal(t, map[string]any{"name": "echo", "source": "dynamic"}, pre["mcp_server"])
			},
		},
		{
			name:       "an edit creates the file it names",
			steps:      "steps:\n  - {do: tool, name: Write, kind: edit, target: docs/README.md, edit_after: hello}\n",
			wantEvents: []string{"PreToolUse", "PostToolUse"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				written, err := os.ReadFile(filepath.Join(h.cwd, "docs", "README.md"))
				require.NoError(t, err)
				require.Equal(t, "hello", string(written))
				require.Equal(t, "hello", dig(t, h.named("PreToolUse")[0], "tool_input", "content"))
			},
		},
		{
			name:       "an edit with a before text rewrites nothing on disk",
			steps:      "steps:\n  - {do: tool, name: Edit, kind: edit, target: a.txt, edit_before: a, edit_after: b}\n",
			wantEvents: []string{"PreToolUse", "PostToolUse"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				require.NoFileExists(t, filepath.Join(h.cwd, "a.txt"))
				input := h.named("PreToolUse")[0]
				require.Equal(t, "a", dig(t, input, "tool_input", "old_string"))
				require.Equal(t, "b", dig(t, input, "tool_input", "new_string"))
			},
		},
		{
			name:       "generated output",
			steps:      "steps:\n  - {do: tool, name: Bash, kind: execute, target: build, output_lines: 2, output_stream: streaming}\n",
			wantEvents: []string{"PreToolUse", "PostToolUse"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				post := h.named("PostToolUse")[0]
				require.Equal(t, "[00001] build step 1 of 2: ok\n[00002] build step 2 of 2: ok\n", dig(t, post, "tool_response", "stdout"))
				require.Contains(t, h.out.String(), "streaming")
			},
		},
		{
			name:       "generated patch",
			steps:      "steps:\n  - {do: tool, name: Write, kind: edit, target: big.txt, patch_lines: 3}\n",
			wantEvents: []string{"PreToolUse", "PostToolUse"},
			check: func(
				t *testing.T,
				h *harness,
			) {
				t.Helper()
				post := h.named("PostToolUse")[0]
				require.Equal(t, 3, number(t, dig(t, post, "tool_response", "structuredPatch", "0", "newLines")))
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, tc.steps, nil, "")
			h.queueReplies(tc.replies)
			require.NoError(t, h.session.Prompt(context.Background(), "go"))
			require.Equal(t, tc.wantEvents, betweenTurn(h.Events()))
			verify(t, h, tc.check)
		})
	}
}

func TestTurnToolTracksBackgroundTasksForTheStopHook(t *testing.T) {
	steps := `steps:
  - {do: tool, name: Bash, kind: execute, target: sleep 25, spawns_shell: sh1, title: Background sleep}
  - {do: tool, name: Monitor, kind: execute, target: tail, spawns_shell: mon1}
  - {do: tool, name: Task, kind: subagent, spawns_scope: sub1, title: Survey}
  - {do: tool, name: TaskStop, kind: meta, stops_shell: sh1}
`
	h := newHarness(t, steps, nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "go"))
	stop := h.named("Stop")[0]
	require.Len(t, dig(t, stop, "background_tasks"), 2)
	require.Equal(t, "mon1", dig(t, stop, "background_tasks", "0", "id"))
	require.Equal(t, "monitor", dig(t, stop, "background_tasks", "0", "type"))
	require.Equal(t, "sub1", dig(t, stop, "background_tasks", "1", "id"))
	require.Equal(t, "subagent", dig(t, stop, "background_tasks", "1", "type"))
	responses := h.named("PostToolUse")
	require.Equal(t, "sh1", dig(t, responses[0], "tool_response", "backgroundTaskId"))
	require.Equal(t, "mon1", dig(t, responses[1], "tool_response", "taskId"))
	require.Equal(t, "sub1", dig(t, responses[2], "tool_response", "agentId"))
	require.Equal(t, "sh1", dig(t, responses[3], "tool_input", "task_id"))
}

func (h *harness) queueReplies(
	replies map[string]string,
) {
	for route, reply := range replies {
		h.queueReply(route, reply)
	}
}

func verify(
	t *testing.T,
	h *harness,
	check func(*testing.T, *harness),
) {
	t.Helper()
	if check != nil {
		check(t, h)
	}
}

func betweenTurn(
	events []string,
) (
	between []string,
) {
	for _, event := range events {
		if !slices.Contains([]string{"SessionStart", "UserPromptSubmit", "Stop"}, event) {
			between = append(between, event)
		}
	}
	return between
}

func TestTurnReleaseDropsBackgroundTasksWithoutAHook(t *testing.T) {
	steps := `steps:
  - {do: tool, name: Bash, kind: execute, target: one, spawns_shell: sh1}
  - {do: tool, name: Bash, kind: execute, target: two, spawns_shell: sh2}
  - {do: release, shells: [sh1]}
`
	h := newHarness(t, steps, nil, "")
	require.NoError(t, h.session.Prompt(context.Background(), "go"))
	require.Len(t, h.named("PostToolUse"), 2)
	stop := h.named("Stop")[0]
	require.Len(t, dig(t, stop, "background_tasks"), 1)
	require.Equal(t, "sh2", dig(t, stop, "background_tasks", "0", "id"))
}

func TestTurnMCP(t *testing.T) {
	tests := []struct {
		name       string
		tool       string
		show       string
		wantServer string
		wantTool   string
		wantText   bool
	}{
		{name: "explicit server", tool: "crw_git/branch_out", wantServer: "crw_git", wantTool: "branch_out", wantText: true},
		{name: "owner is looked up", tool: "branch_out", wantServer: "crw_git", wantTool: "branch_out", wantText: true},
		{name: "hidden result", tool: "crw_git/branch_out", show: ", show: false", wantServer: "crw_git", wantTool: "branch_out"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake, server := NewMCPFake(t, ReplyJSON, "branch_out")
			steps := "steps:\n  - {do: mcp, tool: " + tc.tool + ", args: {base: main}" + tc.show + "}\n"
			h := newHarness(t, steps, rpc.MCPConfig{"crw_git": {URL: server.URL, Headers: map[string]string{"Authorization": "Bearer tok"}}}, "")
			require.NoError(t, h.session.Prompt(context.Background(), "go"))
			pre, post := h.named("PreToolUse")[0], h.named("PostToolUse")[0]
			require.Equal(t, "mcp__"+tc.wantServer+"__"+tc.wantTool, pre["tool_name"])
			require.Equal(t, map[string]any{"name": tc.wantServer, "source": "dynamic"}, pre["mcp_server"])
			require.Equal(t, map[string]any{"base": "main"}, pre["tool_input"])
			require.Contains(t, words(t, dig(t, post, "tool_response", "content", "0", "text")), "done")
			require.Equal(t, []map[string]any{{"base": "main"}}, fake.Args)
			require.Equal(t, tc.wantText, len(h.named("MessageDisplay")) > 0)
		})
	}
}

func TestTurnMCPReportsAFailure(t *testing.T) {
	tests := []struct {
		name    string
		servers rpc.MCPConfig
		tool    string
	}{
		{name: "no server offers the tool", servers: rpc.MCPConfig{}, tool: "missing"},
		{name: "unknown explicit server", servers: rpc.MCPConfig{}, tool: "nope/branch_out"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, "steps:\n  - {do: mcp, tool: "+tc.tool+"}\n", tc.servers, "")
			require.NoError(t, h.session.Prompt(context.Background(), "go"))
			require.Len(t, h.named("PostToolUseFailure"), 1)
			require.Contains(t, h.out.String(), "answered")
		})
	}
}

func TestSplitMCPTool(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantServer string
		wantTool   string
	}{
		{name: "bare", input: "get_review_scope", wantTool: "get_review_scope"},
		{name: "qualified", input: "crw_git/get_review_scope", wantServer: "crw_git", wantTool: "get_review_scope"},
		{name: "claude prefixed", input: "mcp__crowbar__set_chat_title", wantServer: "crowbar", wantTool: "set_chat_title"},
		{name: "claude prefixed without a server", input: "mcp__set_chat_title", wantTool: "set_chat_title"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server, tool := splitMCPTool(tc.input)
			require.Equal(t, tc.wantServer, server)
			require.Equal(t, tc.wantTool, tool)
		})
	}
}

func TestTurnAsk(t *testing.T) {
	tests := []struct {
		name      string
		steps     string
		wantCalls int
		check     func(*testing.T, []map[string]any, string)
	}{
		{
			name:      "a tool permission",
			steps:     "steps:\n  - {do: ask, message: Run it, tool_name: Bash, tool_target: rm -rf x, suggestions: [{type: addRules}]}\n",
			wantCalls: 1,
			check: func(
				t *testing.T,
				requests []map[string]any,
				screen string,
			) {
				t.Helper()
				require.Equal(t, "Bash", requests[0]["tool_name"])
				require.Equal(t, map[string]any{"command": "rm -rf x"}, requests[0]["tool_input"])
				require.Len(t, requests[0]["permission_suggestions"], 1)
				require.Contains(t, screen, "? Run it (answer in Crowbar)")
				require.Contains(t, screen, "answered: allowed")
			},
		},
		{
			name:      "an edit permission names the file",
			steps:     "steps:\n  - {do: ask, tool_name: Edit, tool_target: src/a.ts}\n",
			wantCalls: 1,
			check: func(
				t *testing.T,
				requests []map[string]any,
				_ string,
			) {
				t.Helper()
				require.Equal(t, map[string]any{"file_path": "src/a.ts"}, requests[0]["tool_input"])
			},
		},
		{
			name:      "questions become the ask-user tool",
			steps:     "steps:\n  - {do: ask, message: Pick, questions: [{question: 'Which one'}]}\n",
			wantCalls: 1,
			check: func(
				t *testing.T,
				requests []map[string]any,
				_ string,
			) {
				t.Helper()
				require.Equal(t, "AskUserQuestion", requests[0]["tool_name"])
				require.Len(t, dig(t, requests[0], "tool_input", "questions"), 1)
			},
		},
		{
			name:      "an mcp tool carries its server",
			steps:     "steps:\n  - {do: ask, tool_name: shout, mcp_server: echo}\n",
			wantCalls: 1,
			check: func(
				t *testing.T,
				requests []map[string]any,
				_ string,
			) {
				t.Helper()
				require.Equal(t, "mcp__echo__shout", requests[0]["tool_name"])
				require.Equal(t, map[string]any{"name": "echo", "source": "dynamic"}, requests[0]["mcp_server"])
			},
		},
		{
			name:      "parallel asks are told apart",
			steps:     "steps:\n  - {do: ask, message: Allow, tool_name: Bash, parallel: 3}\n",
			wantCalls: 3,
			check: func(
				t *testing.T,
				requests []map[string]any,
				_ string,
			) {
				t.Helper()
				var labels []string
				for _, request := range requests {
					labels = append(labels, words(t, dig(t, request, "tool_input", "description")))
				}
				require.ElementsMatch(t, []string{"Allow (1)", "Allow (2)", "Allow (3)"}, labels)
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, tc.steps, nil, "")
			require.NoError(t, h.session.Prompt(context.Background(), "go"))
			requests := h.named("PermissionRequest")
			require.Len(t, requests, tc.wantCalls)
			tc.check(t, requests, h.out.String())
		})
	}
}

func TestTurnAskReportsADeniedAnswer(t *testing.T) {
	h := newHarness(t, "steps:\n  - {do: ask, tool_name: Bash}\n", nil, "")
	h.queueReply("permission", `{"hookSpecificOutput":{"decision":{"behavior":"deny"}}}`)
	require.NoError(t, h.session.Prompt(context.Background(), "go"))
	require.Contains(t, h.out.String(), "answered: denied")
}

func TestTurnElicit(t *testing.T) {
	tests := []struct {
		name     string
		steps    string
		wantMode string
	}{
		{name: "form by default", steps: "steps:\n  - {do: elicit, message: Pick one, mcp_server: srv, schema: {type: object}}\n", wantMode: "form"},
		{name: "given mode", steps: "steps:\n  - {do: elicit, message: Open, mode: url}\n", wantMode: "url"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, tc.steps, nil, "")
			require.NoError(t, h.session.Prompt(context.Background(), "go"))
			request := h.named("Elicitation")[0]
			require.Equal(t, tc.wantMode, request["mode"])
			require.NotEmpty(t, request["message"])
		})
	}
}

func TestAskCall(t *testing.T) {
	tests := []struct {
		name string
		ask  inquiry.Ask
		want string
	}{
		{name: "defaults to a shell command", ask: inquiry.Ask{}, want: "Bash"},
		{name: "named tool", ask: inquiry.Ask{ToolName: "Write"}, want: "Write"},
		{name: "already qualified mcp name", ask: inquiry.Ask{ToolName: "mcp__a__b", MCPServer: "a"}, want: "mcp__a__b"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, askCall(tc.ask, payload.Scope{}, "").Name)
		})
	}
}
