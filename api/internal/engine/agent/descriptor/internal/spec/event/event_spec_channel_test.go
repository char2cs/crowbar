package event_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

const channelSplitYAML = `
events:
  tool_pre:
    required: [session_id, tool_id, tool_name]
    api:
      in: item/started
      when: { item.type: { any_of: [commandExecution, fileChange] } }
      map: { session_id: threadId, tool_id: item.id }
      fixtures: [item-started.commandExecution.json]
    hooks:
      in: PreToolUse
      map: { session_id: session_id, tool_id: tool_use_id }
      fixtures: [pre-tool-use.bash.json]
`

const askChannelSplitYAML = `
events:
  permission:
    api:
      ask: [item/commandExecution/requestApproval, item/fileChange/requestApproval]
    hooks:
      ask: PermissionRequest
`

func TestEventSpec_ChannelBlocksParse(t *testing.T) {
	declaredEvent := decodeDescriptor(t, channelSplitYAML).Events["tool_pre"]

	require.NotNil(t, declaredEvent.API)
	require.NotNil(t, declaredEvent.Hooks)
	assert.True(t, declaredEvent.HasChannelBlocks())
	assert.Equal(t, wire.Ref{"item/started"}, declaredEvent.API.In)
	assert.Equal(t, []string{"commandExecution", "fileChange"}, declaredEvent.API.When["item.type"])
	assert.Equal(t, wire.Ref{"PreToolUse"}, declaredEvent.Hooks.In)
}

func TestEventSpec_WireEventFor(t *testing.T) {
	split := decodeDescriptor(t, channelSplitYAML).Events["tool_pre"]
	ask := decodeDescriptor(t, askChannelSplitYAML).Events["permission"]
	legacy := decodeDescriptor(t, "events:\n  turn_stop:\n    in: turn/completed\n").Events["turn_stop"]
	testCases := []struct {
		name          string
		event         event.Spec
		channel       wire.Channel
		wantWire      wire.Ref
		wantDirection string
	}{
		{"api block", split, wire.ChannelAPI, wire.Ref{"item/started"}, "in"},
		{"hooks block", split, wire.ChannelHooks, wire.Ref{"PreToolUse"}, "in"},
		{"undeclared channel of a split event", split, "oneshot", nil, ""},
		{"api ask block", ask, wire.ChannelAPI, wire.Ref{"item/commandExecution/requestApproval", "item/fileChange/requestApproval"}, "ask"},
		{"hooks ask block", ask, wire.ChannelHooks, wire.Ref{"PermissionRequest"}, "ask"},
		{"legacy event on api", legacy, wire.ChannelAPI, wire.Ref{"turn/completed"}, "in"},
		{"legacy event on hooks", legacy, wire.ChannelHooks, wire.Ref{"turn/completed"}, "in"},
		{"legacy event on no channel", legacy, "", wire.Ref{"turn/completed"}, "in"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			wired, direction := testCase.event.WireEventFor(testCase.channel)

			assert.Equal(t, testCase.wantWire, wired)
			assert.Equal(t, testCase.wantDirection, direction)
		})
	}
}

func TestEventSpec_WhenFor(t *testing.T) {
	split := decodeDescriptor(t, channelSplitYAML).Events["tool_pre"]
	legacy := decodeDescriptor(t, "events:\n  turn_stop:\n    in: x\n    when: { turn.status: completed }\n").Events["turn_stop"]

	assert.Equal(t, []string{"commandExecution", "fileChange"}, split.WhenFor(wire.ChannelAPI)["item.type"])
	assert.Empty(t, split.WhenFor(wire.ChannelHooks))
	assert.Empty(t, split.WhenFor("oneshot"))
	assert.False(t, legacy.HasChannelBlocks())
	for _, channel := range []wire.Channel{wire.ChannelAPI, wire.ChannelHooks, ""} {
		assert.Equal(t, []string{"completed"}, legacy.WhenFor(channel)["turn.status"])
	}
}

func TestEventSpec_AnyWireEvent(t *testing.T) {
	split := decodeDescriptor(t, channelSplitYAML).Events["tool_pre"]
	ask := decodeDescriptor(t, askChannelSplitYAML).Events["permission"]
	hooksOnly := decodeDescriptor(t, "events:\n  x:\n    hooks:\n      in: Only\n").Events["x"]
	testCases := []struct {
		name          string
		event         event.Spec
		wantWire      wire.Ref
		wantDirection string
	}{
		{"top level wire wins", event.Spec{In: wire.Ref{"top"}}, wire.Ref{"top"}, "in"},
		{"api block first", split, wire.Ref{"item/started"}, "in"},
		{"ask block", ask, wire.Ref{"item/commandExecution/requestApproval", "item/fileChange/requestApproval"}, "ask"},
		{"hooks block as a last resort", hooksOnly, wire.Ref{"Only"}, "in"},
		{"nothing declared", event.Spec{}, nil, ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			wired, direction := testCase.event.AnyWireEvent()

			assert.Equal(t, testCase.wantWire, wired)
			assert.Equal(t, testCase.wantDirection, direction)
		})
	}
}

func decodeDescriptor(
	t *testing.T,
	document string,
) (descriptor spec.Descriptor) {
	t.Helper()
	require.NoError(t, yaml.Unmarshal([]byte(document), &descriptor))
	return descriptor
}

func TestSpecLeavesRunningOn(t *testing.T) {
	declared := event.Spec{
		API:   &wire.ChannelBlock{LeavesRunning: []string{"runProgram"}},
		Hooks: &wire.ChannelBlock{},
	}
	tests := []struct {
		name    string
		spec    event.Spec
		channel wire.Channel
		want    []string
	}{
		{name: "the channel that says so", spec: declared, channel: wire.ChannelAPI, want: []string{"runProgram"}},
		{name: "the channel that does not", spec: declared, channel: wire.ChannelHooks},
		{name: "an event without channel blocks", channel: wire.ChannelAPI},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.spec.LeavesRunningOn(tc.channel))
		})
	}
}
