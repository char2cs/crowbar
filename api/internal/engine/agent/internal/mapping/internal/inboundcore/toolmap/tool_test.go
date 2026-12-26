package toolmap_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestParse_ToolFailCarriesTheErrorAndDuration(t *testing.T) {
	d := descriptorWithFields(descriptor.HookToolFail, descriptor.FieldMap{
		"tool_id": descriptor.Paths("tool_use_id"), "tool_name": descriptor.Paths("tool_name"),
		"tool_result": descriptor.Paths("tool_response", "error"), "tool_error": descriptor.Paths("error"),
		"duration_ms": descriptor.Paths("duration_ms"),
	})
	raw := []byte(`{"tool_use_id":"t1","tool_name":"Bash","error":"exit status 1",
	  "is_interrupt":false,"duration_ms":42}`)

	ev, err := parse(d, descriptor.HookToolFail, raw)

	require.NoError(t, err)
	require.NotNil(t, ev.Tool)
	assert.Equal(t, "t1", ev.Tool.ID)
	assert.Equal(t, "exit status 1", ev.Tool.Error)
	assert.Equal(t, 42, ev.Tool.DurationMS)
	assert.Equal(t, "exit status 1", string(ev.Tool.Result),
		"the result alternation falls through to error when there is no response")
}

func TestParse_ToolCarriesTitleServerToolAndExit(t *testing.T) {
	d := descriptorWithFields(descriptor.HookToolPost, descriptor.FieldMap{
		"tool_title": descriptor.Paths("description"), "mcp_server": descriptor.Paths("server"), "mcp_tool": descriptor.Paths("tool"),
		"exit_code": descriptor.Paths("exit"), "interrupted": descriptor.Paths("cut"),
	})

	ev, err := parse(d, descriptor.HookToolPost,
		[]byte(`{"description":"List files","server":"echo","tool":"shout","exit":0,"cut":true}`))

	require.NoError(t, err)
	assert.Equal(t, "List files", ev.Tool.Title)
	assert.Equal(t, "echo", ev.Tool.MCPServer)
	assert.Equal(t, "shout", ev.Tool.MCPTool)
	require.NotNil(t, ev.Tool.ExitCode, "an exit code of 0 is reported, not absent")
	assert.Zero(t, *ev.Tool.ExitCode)
	assert.True(t, ev.Tool.Interrupted)

	bare, err := parse(d, descriptor.HookToolPost, []byte(`{"server":"echo"}`))
	require.NoError(t, err)
	assert.Nil(t, bare.Tool.ExitCode, "a payload with no exit code leaves it absent")
	assert.False(t, bare.Tool.Interrupted)
}

func TestParse_ToolResultAlternationPrefersTheResponse(t *testing.T) {
	d := descriptorWithFields(descriptor.HookToolFail, descriptor.FieldMap{
		"tool_result": descriptor.Paths("tool_response", "error"), "tool_error": descriptor.Paths("error"),
	})

	ev, err := parse(d, descriptor.HookToolFail,
		[]byte(`{"tool_response":"partial output","error":"exit status 1"}`))

	require.NoError(t, err)
	require.NotNil(t, ev.Tool)
	assert.Equal(t, "partial output", string(ev.Tool.Result))
}

func TestParse_BuildsAToolEventForBothToolPhases(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{
		descriptor.HookToolPre: {
			"tool_id": "tool_use_id", "tool_name": "tool_name",
			"tool_target": "tool_input.file_path", "tool_input": "tool_input",
		},
		descriptor.HookToolPost: {
			"tool_id": "tool_use_id", "tool_name": "tool_name",
			"tool_result": "tool_response", "duration_ms": "duration_ms",
		},
	})

	pre, err := parse(d, descriptor.HookToolPre,
		[]byte(`{"tool_use_id":"t1","tool_name":"Edit","tool_input":{"file_path":"a.go"}}`))
	require.NoError(t, err)
	require.NotNil(t, pre.Tool)
	assert.Equal(t, "t1", pre.Tool.ID)
	assert.Equal(t, "Edit", pre.Tool.Name)
	assert.Equal(t, "a.go", pre.Tool.Target)
	assert.JSONEq(t, `{"file_path":"a.go"}`, string(pre.Tool.Input))

	post, err := parse(d, descriptor.HookToolPost,
		[]byte(`{"tool_use_id":"t1","tool_name":"Edit","tool_response":"ok","duration_ms":42}`))
	require.NoError(t, err)
	require.NotNil(t, post.Tool)
	assert.Equal(t, "ok", string(post.Tool.Result))
	assert.Equal(t, 42, post.Tool.DurationMS)
}

func TestParse_ToolPostCarriesTheScopesItNames(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{
		descriptor.HookToolPost: {
			"tool_id": "tool_use_id", "spawns_scope": "receiver_thread", "addresses_scope": "receiver_thread",
		},
	})

	ev, err := parse(d, descriptor.HookToolPost,
		[]byte(`{"tool_use_id":"t1","receiver_thread":"child-1"}`))

	require.NoError(t, err)
	require.NotNil(t, ev.Tool)
	assert.Equal(t, "child-1", ev.Tool.SpawnsScope)
	assert.Equal(t, "child-1", ev.Tool.AddressesScope)
}

func TestParse_ToolPostWithNoScopeMappingLeavesItEmpty(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{
		descriptor.HookToolPost: {"tool_id": "tool_use_id"},
	})

	ev, err := parse(d, descriptor.HookToolPost, []byte(`{"tool_use_id":"t1"}`))

	require.NoError(t, err)
	require.NotNil(t, ev.Tool)
	assert.Empty(t, ev.Tool.SpawnsScope)
}

func TestParse_ToolTargetTakesTheFirstMappedPathThatHasAValue(t *testing.T) {
	d := &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookToolPre: {
			In: descriptor.WireRef{descriptor.HookToolPre},
			Map: descriptor.FieldMap{
				"tool_target": descriptor.Paths("tool_input.file_path", "tool_input.command", "tool_input.url"),
			},
		},
	}}
	d.Runtime.Hooks.Format = "json"
	testCases := []struct {
		name    string
		payload string
		want    string
	}{
		{"file edit", `{"tool_input":{"file_path":"a.go"}}`, "a.go"},
		{"shell call", `{"tool_input":{"command":"go test ./..."}}`, "go test ./..."},
		{"fetch", `{"tool_input":{"url":"https://x"}}`, "https://x"},
		{"first wins", `{"tool_input":{"file_path":"a.go","command":"ls"}}`, "a.go"},
		{"none present", `{"tool_input":{}}`, ""},
		{"empty string is skipped", `{"tool_input":{"file_path":"","command":"ls"}}`, "ls"},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ev, err := parse(d, descriptor.HookToolPre, []byte(tc.payload))
			require.NoError(t, err)
			require.NotNil(t, ev.Tool)
			assert.Equal(t, tc.want, ev.Tool.Target)
		})
	}
}

func descriptorWithFields(
	canonical string,
	fields descriptor.FieldMap,
) (d *descriptor.Descriptor) {
	d = &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		canonical: {In: descriptor.WireRef{canonical}, Map: fields},
	}}
	d.Runtime.Hooks.Format = "json"
	return d
}
