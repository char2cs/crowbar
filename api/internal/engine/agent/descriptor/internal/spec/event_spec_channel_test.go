package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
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
	event := decodeDescriptor(t, channelSplitYAML).Events["tool_pre"]

	require.NotNil(t, event.API)
	require.NotNil(t, event.Hooks)
	assert.True(t, event.HasChannelBlocks())
	assert.Equal(t, spec.WireRef{"item/started"}, event.API.In)
	assert.Equal(t, []string{"commandExecution", "fileChange"}, event.API.When["item.type"])
	assert.Equal(t, spec.WireRef{"PreToolUse"}, event.Hooks.In)
}

func TestEventSpec_WireEventFor(t *testing.T) {
	split := decodeDescriptor(t, channelSplitYAML).Events["tool_pre"]
	ask := decodeDescriptor(t, askChannelSplitYAML).Events["permission"]
	legacy := decodeDescriptor(t, "events:\n  turn_stop:\n    in: turn/completed\n").Events["turn_stop"]
	testCases := []struct {
		name          string
		event         spec.EventSpec
		channel       spec.Channel
		wantWire      spec.WireRef
		wantDirection string
	}{
		{"api block", split, spec.ChannelAPI, spec.WireRef{"item/started"}, "in"},
		{"hooks block", split, spec.ChannelHooks, spec.WireRef{"PreToolUse"}, "in"},
		{"undeclared channel of a split event", split, "oneshot", nil, ""},
		{"api ask block", ask, spec.ChannelAPI, spec.WireRef{"item/commandExecution/requestApproval", "item/fileChange/requestApproval"}, "ask"},
		{"hooks ask block", ask, spec.ChannelHooks, spec.WireRef{"PermissionRequest"}, "ask"},
		{"legacy event on api", legacy, spec.ChannelAPI, spec.WireRef{"turn/completed"}, "in"},
		{"legacy event on hooks", legacy, spec.ChannelHooks, spec.WireRef{"turn/completed"}, "in"},
		{"legacy event on no channel", legacy, "", spec.WireRef{"turn/completed"}, "in"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			wire, direction := testCase.event.WireEventFor(testCase.channel)

			assert.Equal(t, testCase.wantWire, wire)
			assert.Equal(t, testCase.wantDirection, direction)
		})
	}
}

func TestEventSpec_WhenFor(t *testing.T) {
	split := decodeDescriptor(t, channelSplitYAML).Events["tool_pre"]
	legacy := decodeDescriptor(t, "events:\n  turn_stop:\n    in: x\n    when: { turn.status: completed }\n").Events["turn_stop"]

	assert.Equal(t, []string{"commandExecution", "fileChange"}, split.WhenFor(spec.ChannelAPI)["item.type"])
	assert.Empty(t, split.WhenFor(spec.ChannelHooks))
	assert.Empty(t, split.WhenFor("oneshot"))
	assert.False(t, legacy.HasChannelBlocks())
	for _, channel := range []spec.Channel{spec.ChannelAPI, spec.ChannelHooks, ""} {
		assert.Equal(t, []string{"completed"}, legacy.WhenFor(channel)["turn.status"])
	}
}

func TestEventSpec_AnyWireEvent(t *testing.T) {
	split := decodeDescriptor(t, channelSplitYAML).Events["tool_pre"]
	ask := decodeDescriptor(t, askChannelSplitYAML).Events["permission"]
	hooksOnly := decodeDescriptor(t, "events:\n  x:\n    hooks:\n      in: Only\n").Events["x"]
	testCases := []struct {
		name          string
		event         spec.EventSpec
		wantWire      spec.WireRef
		wantDirection string
	}{
		{"top level wire wins", spec.EventSpec{In: spec.WireRef{"top"}}, spec.WireRef{"top"}, "in"},
		{"api block first", split, spec.WireRef{"item/started"}, "in"},
		{"ask block", ask, spec.WireRef{"item/commandExecution/requestApproval", "item/fileChange/requestApproval"}, "ask"},
		{"hooks block as a last resort", hooksOnly, spec.WireRef{"Only"}, "in"},
		{"nothing declared", spec.EventSpec{}, nil, ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			wire, direction := testCase.event.AnyWireEvent()

			assert.Equal(t, testCase.wantWire, wire)
			assert.Equal(t, testCase.wantDirection, direction)
		})
	}
}
