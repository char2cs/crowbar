package apiframe_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func loadCodex(t *testing.T) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(t.Context(), "codex", nil)
	require.NoError(t, err)
	return d
}

func item(
	kind string,
	status string,
) map[string]any {
	fields := map[string]any{"type": kind, "id": "i1"}
	if status != "" {
		fields["status"] = status
	}
	return map[string]any{"item": fields}
}

func turn(status string) map[string]any {
	return map[string]any{"threadId": "t", "turn": map[string]any{"id": "tn", "status": status}}
}

func TestResolveDispatch_Codex(t *testing.T) {
	tests := []struct {
		name   string
		wire   string
		params map[string]any
		want   string
	}{
		{name: "a plain event", wire: "turn/completed", params: turn("completed"), want: "turn_stop"},
		{name: "an interrupted turn is still an ordinary stop", wire: "turn/completed", params: turn("interrupted"), want: "turn_stop"},
		{name: "a failed turn routes to turn_failed", wire: "turn/completed", params: turn("failed"), want: "turn_failed"},
		{name: "a sum type is told apart by its item type", wire: "item/started", params: item("userMessage", ""), want: "user_prompt"},
		{name: "a command item starts a tool", wire: "item/started", params: item("commandExecution", ""), want: "tool_pre"},
		{name: "a file change item starts a tool", wire: "item/started", params: item("fileChange", ""), want: "tool_pre"},
		{name: "an mcp item starts a tool", wire: "item/started", params: item("mcpToolCall", ""), want: "tool_pre"},
		{name: "a web search item starts a tool", wire: "item/started", params: item("webSearch", ""), want: "tool_pre"},
		{name: "a dynamic tool item starts a tool", wire: "item/started", params: item("dynamicToolCall", ""), want: "tool_pre"},
		{name: "a completed tool item closes via tool_post", wire: "item/completed", params: item("commandExecution", "completed"), want: "tool_post"},
		{name: "a statusless tool item still closes via tool_post", wire: "item/completed", params: item("webSearch", ""), want: "tool_post"},
		{name: "a failed tool item routes to tool_fail", wire: "item/completed", params: item("commandExecution", "failed"), want: "tool_fail"},
		{name: "a declined tool item routes to tool_fail", wire: "item/completed", params: item("commandExecution", "declined"), want: "tool_fail"},
		{name: "a command approval ask is a permission", wire: "item/commandExecution/requestApproval", params: map[string]any{"command": "ls"}, want: "permission"},
		{name: "a file change approval ask is a permission", wire: "item/fileChange/requestApproval", params: map[string]any{"reason": nil}, want: "permission"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			canonical, ok := apiframe.ResolveDispatch(loadCodex(t), tc.wire, tc.params)

			require.True(t, ok)
			assert.Equal(t, tc.want, canonical)
		})
	}
}

func TestResolveDispatch_Codex_Unresolved(t *testing.T) {
	tests := []struct {
		name   string
		wire   string
		params map[string]any
	}{
		{name: "a wire method nobody declared", wire: "some/method/nobody/declared", params: map[string]any{}},
		{name: "outbound events are never candidates", wire: "turn/start", params: map[string]any{}},
		{name: "the permissions approval is not the approval wire", wire: "item/permissions/requestApproval", params: map[string]any{}},
		{name: "a when clause that does not match falls through", wire: "item/started", params: item("reasoning", "")},
		{name: "idle thread status ends no turn", wire: "thread/status/changed", params: map[string]any{"status": map[string]any{"type": "idle"}}},
		{name: "system error thread status ends no turn", wire: "thread/status/changed", params: map[string]any{"status": map[string]any{"type": "systemError"}}},
		{name: "not loaded thread status ends no turn", wire: "thread/status/changed", params: map[string]any{"status": map[string]any{"type": "notLoaded"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, ok := apiframe.ResolveDispatch(loadCodex(t), tc.wire, tc.params)

			assert.False(t, ok)
		})
	}
}

func TestResolveDispatch_ChannelBlocks(t *testing.T) {
	d := &descriptor.Descriptor{
		Runtime: descriptor.RuntimeSpec{Transport: "api"},
		Events: map[string]descriptor.EventSpec{
			"tool_pre": {
				API: &descriptor.ChannelBlock{
					In:   descriptor.WireRef{"item/started"},
					When: descriptor.WhenMap{"item.type": {"commandExecution", "fileChange"}},
				},
				Hooks: &descriptor.ChannelBlock{In: descriptor.WireRef{"PreToolUse"}},
			},
			"permission": {
				API:   &descriptor.ChannelBlock{Ask: descriptor.WireRef{"approval/request"}},
				Hooks: &descriptor.ChannelBlock{Ask: descriptor.WireRef{"PermissionRequest"}},
			},
			"subagent_pre": {Transport: "hooks", In: descriptor.WireRef{"SubagentStart"}},
		},
	}
	tests := []struct {
		name   string
		wire   string
		params map[string]any
		want   string
	}{
		{name: "the api block's own in resolves", wire: "item/started", params: item("commandExecution", ""), want: "tool_pre"},
		{name: "the api block's own ask resolves", wire: "approval/request", params: map[string]any{}, want: "permission"},
		{name: "a hooks wire name does not resolve on the api transport", wire: "PreToolUse", params: map[string]any{}},
		{name: "a hooks ask name does not resolve on the api transport", wire: "PermissionRequest", params: map[string]any{}},
		{name: "the api block's when clause still gates the sum type", wire: "item/started", params: item("reasoning", "")},
		{name: "a flat hooks event is never an api candidate", wire: "SubagentStart", params: map[string]any{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			canonical, ok := apiframe.ResolveDispatch(d, tc.wire, tc.params)

			assert.Equal(t, tc.want != "", ok)
			assert.Equal(t, tc.want, canonical)
		})
	}
}

func TestDispatchRiders_AFrameDeclaredAlsoCarriesItsDiff(t *testing.T) {
	d := &descriptor.Descriptor{
		Runtime: descriptor.RuntimeSpec{Transport: "api"},
		Events: map[string]descriptor.EventSpec{
			"tool_post":   {In: descriptor.WireRef{"tool/done"}},
			"diff_update": {In: descriptor.WireRef{"tool/done"}, Also: true},
		},
	}
	params := map[string]any{"id": "t1", "diff": "--- a/f\n+++ b/f\n"}

	primary, ok := apiframe.ResolveDispatch(d, "tool/done", params)

	require.True(t, ok)
	assert.Equal(t, "tool_post", primary, "a rider is never the frame's own event")
	assert.Equal(t, []string{"diff_update"}, apiframe.DispatchRiders(d, "tool/done", params))
	assert.Empty(t, apiframe.DispatchRiders(d, "tool/other", params))
}

func TestResolveDispatch_ARiderAloneIsNotAPrimary(t *testing.T) {
	d := &descriptor.Descriptor{
		Runtime: descriptor.RuntimeSpec{Transport: "api"},
		Events: map[string]descriptor.EventSpec{
			"diff_update": {In: descriptor.WireRef{"tool/done"}, Also: true},
		},
	}

	_, ok := apiframe.ResolveDispatch(d, "tool/done", map[string]any{})

	assert.False(t, ok)
}
