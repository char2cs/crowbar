//go:build integration

package tests

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func (c turnChat) scopedToolIDs(t *testing.T, scope string) []string {
	t.Helper()
	var out []string
	for _, r := range ledgerRows(t, c.h, c.chatID) {
		b, err := ledger.DecodeBody[ledger.ToolCall](r)
		if r.Kind == ledger.KindToolCall && r.Scope == scope && err == nil && !slices.Contains(out, b.ToolID) {
			out = append(out, b.ToolID)
		}
	}
	return out
}

func TestRegression_AChildsEarlyFrameSurvivesALateTurnEnd(t *testing.T) {
	c := newTurnChat(t, newHarness(t))
	c.startTurn(t, c.launch, "A")
	c.hook(t, c.launch, "tool_pre", map[string]any{
		"prompt_id": "A", "tool_use_id": "spawn-1", "tool_name": "Agent", "tool_input": map[string]any{"description": "look"},
	})
	postSessionHook(t, c.launch, c.h.url+repoBase(c.imported), "claude", "tool_pre", map[string]any{
		"session_id": "child", "prompt_id": "A", "tool_use_id": "c1", "tool_name": "Bash",
	})
	c.hook(t, c.launch, "turn_stop", map[string]any{"prompt_id": "Z", "last_assistant_message": "late"})
	require.True(t, c.working(t), "precondition: the late end closed nothing")

	c.hook(t, c.launch, "tool_post", map[string]any{
		"prompt_id": "A", "tool_use_id": "spawn-1", "tool_name": "Agent", "tool_response": map[string]any{"agentId": "child"},
	})
	c.h.Quiesce()

	assert.Equal(t, []string{"c1"}, c.scopedToolIDs(t, "child"), "the held frame is drained into its scope")
}

func TestRegression_ARetriedHookDeliveryRecordsItsFactOnce(t *testing.T) {
	h := newHarness(t)
	writeProviderDescriptor(t, h, "answerstub", retryStubProviderDescriptorYAML)
	imported := importWritableWorkspace(t, h)
	chatID, runnerID := createStubChat(t, h, imported, "answerstub")
	base := repoBase(imported)
	postHook(t, h, base, "answerstub", runnerID, "user_prompt", `{"prompt":"go"}`)

	tool := `{"session_id":"s1","tool_use_id":"tool-1","tool_name":"Bash","tool_input":{"command":"touch X"}}`
	ask := `{"session_id":"s1","tool_name":"Bash","tool_input":{"command":"touch X"}}`
	var held []<-chan heldHook
	for range 2 {
		postHook(t, h, base, "answerstub", runnerID, "tool_pre", tool)
		held = append(held, askHook(t.Context(), t, h, base, "answerstub", runnerID, "permission", ask))
		heldChoice(t, h, chatID)
	}
	require.NoError(t, (<-held[0]).err, "the retry is the same ask, so it takes over the first hold")
	h.Quiesce()

	assert.Len(t, toolCalls(t, h, chatID), 1, "a retried tool hook is one tool call")
	assert.Len(t, asksOf(t, h, chatID), 1, "a retried permission is one card")
}

const retryStubProviderDescriptorYAML = `id: answerstub
events:
  user_prompt:
    in: user_prompt
    map:
      message: prompt
  tool_pre:
    in: tool_pre
    map:
      session_id:  session_id
      tool_id:     tool_use_id
      tool_name:   tool_name
      tool_target: tool_input.command
  permission:
    ask: permission
    timeout_seconds: 5
    map:
      session_id: session_id
      message:    tool_name
      tool_name:  tool_name
      tool_target: tool_input.command
      tool_input: tool_input
    reply:
      allow: '{"decision":{"behavior":"allow"}}'
      deny: '{"decision":{"behavior":"deny","message":{reason_json}}}'
runtime:
  transport: hooks
  hooks:
    format: json
`
