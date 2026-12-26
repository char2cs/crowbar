package parse_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/parse"
)

const legacyToolPre = `  tool_pre:
    in: item/started
    when: { item.type: { any_of: [commandExecution, fileChange] } }
    map: { tool_id: item.id }
`

const splitToolPre = `  tool_pre:
    required: [session_id, tool_id, tool_name]
    api:
      in: item/started
      when: { item.type: { any_of: [commandExecution, fileChange] } }
      map: { session_id: threadId, tool_id: item.id, tool_name: item.type }
      fixtures: [item-started.commandExecution.json]
    hooks:
      in: PreToolUse
      map: { session_id: session_id, tool_id: tool_use_id, tool_name: tool_name }
      fixtures: [pre-tool-use.bash.json]
`

const legacyPermission = `  permission:
    ask: approval/request
    timeout_seconds: 270
    map: { prompt_id: "$rpc.id" }
    reply: { allow: '{"decision":"approved"}', deny: '{"decision":"denied"}' }
`

const splitPermission = `  permission:
    required: [session_id, tool_name]
    timeout_seconds: 270
    api:
      ask: approval/request
      map: { prompt_id: "$rpc.id" }
    hooks:
      ask: PermissionRequest
      map: { prompt_id: prompt_id }
    reply: { allow: '{"decision":"approved"}', deny: '{"decision":"denied"}' }
`

func withSplitToolPre() string {
	return replaceOnce(minimalDescriptor, legacyToolPre, splitToolPre)
}

func withSplitPermission() string {
	return replaceOnce(minimalDescriptor, legacyPermission, splitPermission)
}

func TestParse_ChannelBlockEventsParseBesideFlatEvents(t *testing.T) {
	d := mustParse(t, withSplitToolPre())

	toolPre := d.Events["tool_pre"]
	require.NotNil(t, toolPre.API)
	require.NotNil(t, toolPre.Hooks)
	assert.Equal(t, "item/started", toolPre.API.In.Name())
	assert.Equal(t, "PreToolUse", toolPre.Hooks.In.Name())
	assert.Len(t, toolPre.Required, 3)
	assert.Equal(t, "thread/started", d.Events["session_start"].In.Name())
}

func TestParse_AnAskChannelSplitEventIsAnswerable(t *testing.T) {
	d := mustParse(t, withSplitPermission())

	permission := d.Events["permission"]
	assert.Equal(t, "approval/request", permission.API.Ask.Name())
	assert.Equal(t, "PermissionRequest", permission.Hooks.Ask.Name())
	answer, ok := d.AnswerFor("permission")
	require.True(t, ok)
	assert.Equal(t, 270, answer.TimeoutSeconds)
	assert.NotEmpty(t, answer.Responses["allow"])
}

func TestParse_RejectsAnAmbiguousChannelSplit(t *testing.T) {
	tests := []struct {
		name     string
		document string
		want     string
	}{
		{
			name: "a flat in beside channel blocks",
			document: replaceOnce(withSplitToolPre(),
				"  tool_pre:\n    required:", "  tool_pre:\n    in: item/started\n    required:"),
			want: "pick one form",
		},
		{
			name: "a flat map beside channel blocks",
			document: replaceOnce(withSplitToolPre(),
				"    required: [session_id, tool_id, tool_name]\n",
				"    required: [session_id, tool_id, tool_name]\n    map: { tool_id: x }\n"),
			want: "flat when:/map:",
		},
		{
			name: "channel blocks naming no wire",
			document: replaceOnce(replaceOnce(withSplitToolPre(),
				"    api:\n      in: item/started\n", "    api:\n"),
				"    hooks:\n      in: PreToolUse\n", "    hooks:\n"),
			want: "it names nothing",
		},
		{
			name: "a block declaring both in and ask",
			document: replaceOnce(withSplitPermission(),
				"    api:\n      ask: approval/request\n",
				"    api:\n      ask: approval/request\n      in: approval/request\n"),
			want: "declares both in: and ask:",
		},
		{
			name: "a by_wire naming a foreign wire",
			document: replaceOnce(withSplitToolPre(),
				"      fixtures: [item-started.commandExecution.json]\n",
				"      by_wire: { other/method: { tool_name: x } }\n"),
			want: "by_wire",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse.Parse([]byte(tc.document))

			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}
