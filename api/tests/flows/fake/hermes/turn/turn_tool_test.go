package turn_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/internal/testkit"
)

func runWithServers(
	t *testing.T,
	r *testkit.Rig,
	servers ...string,
) []map[string]any {
	t.Helper()
	session := r.Client.Create(servers...)
	require.Nil(t, testkit.ErrorOf(r.Client.Submit(session, "go")))
	return r.Client.Until("message.complete")
}

func TestToolStepsBecomeStartAndCompleteFrames(t *testing.T) {
	tests := []struct {
		name         string
		source       string
		wantStart    map[string]any
		wantComplete map[string]any
	}{
		{
			name:         "a plain tool",
			source:       "steps:\n  - do: tool\n    id: t1\n    name: terminal\n    target: ls\n    title: lists\n    input: {command: ls}\n    result: a b\n",
			wantStart:    map[string]any{"tool_id": "t1", "name": "terminal", "context": "ls", "args": map[string]any{"command": "ls"}},
			wantComplete: map[string]any{"tool_id": "t1", "name": "terminal", "summary": "lists", "result_text": "a b"},
		},
		{
			name:         "an error is its result text",
			source:       "steps:\n  - do: tool\n    id: t1\n    name: read_file\n    error: no such file\n",
			wantStart:    map[string]any{"tool_id": "t1", "name": "read_file"},
			wantComplete: map[string]any{"result_text": "no such file"},
		},
		{
			name:         "a patch rides the completion",
			source:       "steps:\n  - do: tool\n    id: t1\n    name: write_file\n    patch: '--- a'\n",
			wantStart:    map[string]any{"tool_id": "t1"},
			wantComplete: map[string]any{"inline_diff": "--- a"},
		},
		{
			name:         "a background command names its process",
			source:       "steps:\n  - do: tool\n    id: t1\n    name: terminal\n    spawns_shell: proc_1\n",
			wantStart:    map[string]any{"tool_id": "t1"},
			wantComplete: map[string]any{"result": `{"output": "Background process started", "session_id": "proc_1"}`},
		},
		{
			name:         "a monitor adds its watch patterns",
			source:       "steps:\n  - do: tool\n    id: t1\n    name: terminal\n    spawns_shell: proc_2\n    shell_kind: monitor\n",
			wantStart:    map[string]any{"tool_id": "t1"},
			wantComplete: map[string]any{"result": `{"output": "Background process started", "session_id": "proc_2", "watch_patterns": []}`},
		},
		{
			name:         "a kill answers killed",
			source:       "steps:\n  - do: tool\n    id: t1\n    name: process_manage\n    stops_shell: proc_1\n",
			wantStart:    map[string]any{"tool_id": "t1"},
			wantComplete: map[string]any{"result": `{"status": "killed", "session_id": "proc_1"}`},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, events := testkit.RunScript(t, tc.source, "go")

			require.Equal(t, []string{"message.start", "agent.step", "tool.start", "tool.complete", "message.complete"}, testkit.Kinds(events))
			testkit.RequireFields(t, testkit.PayloadOf(events[2]), tc.wantStart)
			testkit.RequireFields(t, testkit.PayloadOf(events[3]), tc.wantComplete)
		})
	}
}

func TestEachToolCallOpensItsOwnModelStep(t *testing.T) {
	_, events := testkit.RunScript(t, "steps:\n  - do: tool\n    name: a\n  - do: tool\n    name: b\n", "go")

	require.Equal(t, []string{
		"message.start", "agent.step", "tool.start", "tool.complete",
		"agent.step", "tool.start", "tool.complete", "message.complete",
	}, testkit.Kinds(events))
	require.InDelta(t, 2, testkit.PayloadOf(events[4])["iteration"], 0)
}

func TestMCPToolsRunThroughTheRelayUnderHermesNames(t *testing.T) {
	r := testkit.NewRig(t, "steps:\n  - do: tool\n    id: t1\n    name: ignored\n    mcp_server: crw_git\n    mcp_tool: get_review_scope\n    input: {base: main}\n")

	events := runWithServers(t, r, "crw_git")

	name := testkit.Text(testkit.PayloadOf(events[2])["name"])
	require.Regexp(t, `^mcp__editor_crw_git_[0-9a-f]{8}__get_review_scope$`, name)
	require.Equal(t, name, testkit.PayloadOf(events[3])["name"])
	require.Equal(t, "called get_review_scope map[base:main]", testkit.PayloadOf(events[3])["result_text"])
	require.Equal(t, 1, r.Relays.Count())
}

func TestMCPStepCallsTheFirstServer(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		servers   []string
		failing   []string
		wantKinds []string
		wantText  string
	}{
		{
			name:      "shown",
			source:    "steps:\n  - do: mcp\n    tool: set_chat_title\n    args: {title: hi}\n",
			servers:   []string{"crw", "crw_git"},
			wantKinds: []string{"message.start", "agent.step", "tool.start", "tool.complete", "message.complete"},
			wantText:  "called set_chat_title map[title:hi]",
		},
		{
			name:      "hidden",
			source:    "steps:\n  - do: mcp\n    tool: set_chat_title\n    show: false\n",
			servers:   []string{"crw"},
			wantKinds: []string{"message.start", "message.complete"},
		},
		{
			name:      "a tool the server lacks",
			source:    "steps:\n  - do: mcp\n    tool: nope\n",
			servers:   []string{"crw"},
			wantKinds: []string{"message.start", "agent.step", "tool.start", "tool.complete", "message.complete"},
			wantText:  "error: crw has no tool nope",
		},
		{
			name:      "a call the relay refuses",
			source:    "steps:\n  - do: mcp\n    tool: set_chat_title\n",
			servers:   []string{"crw"},
			failing:   []string{testkit.MethodToolsCall},
			wantKinds: []string{"message.start", "agent.step", "tool.start", "tool.complete", "message.complete"},
			wantText:  "error: tools/call: relay refused: hermes: relay answered an error",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := testkit.NewRig(t, tc.source)
			r.Relays.Failing = tc.failing

			events := runWithServers(t, r, tc.servers...)

			require.Equal(t, tc.wantKinds, testkit.Kinds(events))
			require.Equal(t, 1, r.Relays.Count())
			require.Equal(t, tc.servers[0], r.Relays.Spawned[0].Name)
			requireResultText(t, events, tc.wantText)
		})
	}
}

func requireResultText(
	t *testing.T,
	events []map[string]any,
	want string,
) {
	t.Helper()
	if want != "" {
		require.Equal(t, want, testkit.PayloadOf(events[3])["result_text"])
	}
}

func TestMCPStepWithoutServersFailsTheTurnAndFreesTheSession(t *testing.T) {
	r := testkit.NewRig(t, "steps:\n  - do: mcp\n    tool: set_chat_title\n")
	session := r.Client.Create()
	require.Nil(t, testkit.ErrorOf(r.Client.Submit(session, "go")))

	require.Eventually(t, func() bool {
		return testkit.ErrorOf(r.Client.Submit(session, "again")) == nil
	}, testkit.Wait, testkit.Wait/100)
	require.Zero(t, r.Relays.Count())
}
