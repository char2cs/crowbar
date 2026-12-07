package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

const eventAccessorYAML = `
events:
  session_start:
    in: session_start
    map: { session_id: session_id }
    fixtures: [SessionStart.json]
    required: [session_id]
    surfaces: [chat]
    status_map: { done: finished }
    kind_map: { cmd: shell }
    shell_kind_map: { bg: monitor }
    steps: { items: plan.items, text: text, status: status }
    locations: { items: locs, path: path, line: line }
    diff_files: { items: files, path: path, diff: diff, kind: kind }
    patch: { unified: diff }
    running_tasks: { items: tasks, id: id }
`

func TestDescriptor_EventFieldsFor(t *testing.T) {
	descriptor := decodeDescriptor(t, channelSplitYAML)
	testCases := []struct {
		name    string
		event   string
		channel spec.Channel
		wantOK  bool
		wantKey string
		want    mapping.Expr
	}{
		{"api block", "tool_pre", spec.ChannelAPI, true, "tool_id", mapping.Paths("item.id")},
		{"hooks block", "tool_pre", spec.ChannelHooks, true, "tool_id", mapping.Paths("tool_use_id")},
		{"undeclared channel is absent", "tool_pre", "oneshot", false, "", nil},
		{"undeclared event is absent", "never_declared", spec.ChannelAPI, false, "", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			fields, ok := descriptor.EventFieldsFor(testCase.event, testCase.channel)

			assert.Equal(t, testCase.wantOK, ok)
			assert.Equal(t, testCase.want, fields[testCase.wantKey])
		})
	}
}

func TestDescriptor_LegacyEventAnswersOnEveryChannel(t *testing.T) {
	descriptor := decodeDescriptor(t, eventAccessorYAML)

	for _, channel := range []spec.Channel{spec.ChannelAPI, spec.ChannelHooks} {
		fields, ok := descriptor.EventFieldsFor("session_start", channel)
		require.True(t, ok)
		assert.Equal(t, mapping.Paths("session_id"), fields["session_id"])
		assert.Equal(t, []string{"SessionStart.json"}, descriptor.EventFixtures("session_start", channel))
	}
	assert.Empty(t, descriptor.EventFixtures("never_declared", spec.ChannelAPI))
}

func TestDescriptor_EventFields(t *testing.T) {
	descriptor := decodeDescriptor(t, eventAccessorYAML)

	fields, ok := descriptor.EventFields("session_start")
	assert.True(t, ok)
	assert.Equal(t, "session_id", fields["session_id"].Literal())

	_, ok = descriptor.EventFields("never_declared")
	assert.False(t, ok)
}

func TestDescriptor_EventFixturesAndRequiredSelectTheChannelBlock(t *testing.T) {
	descriptor := decodeDescriptor(t, channelSplitYAML)

	assert.Equal(t, []string{"session_id", "tool_id", "tool_name"}, descriptor.EventRequired("tool_pre"))
	assert.Equal(t, []string{"item-started.commandExecution.json"}, descriptor.EventFixtures("tool_pre", spec.ChannelAPI))
	assert.Equal(t, []string{"pre-tool-use.bash.json"}, descriptor.EventFixtures("tool_pre", spec.ChannelHooks))
	assert.Empty(t, descriptor.EventFixtures("tool_pre", "oneshot"))
	assert.Empty(t, descriptor.EventRequired("never_declared"))
}

func TestDescriptor_EventWhenFor(t *testing.T) {
	descriptor := decodeDescriptor(t, channelSplitYAML)

	assert.Equal(t, []string{"commandExecution", "fileChange"}, descriptor.EventWhenFor("tool_pre", spec.ChannelAPI)["item.type"])
	assert.Empty(t, descriptor.EventWhenFor("tool_pre", spec.ChannelHooks))
	assert.Empty(t, descriptor.EventWhenFor("never_declared", spec.ChannelAPI))
}

func TestDescriptor_EventAccessorsExposeTheDeclaredBlocks(t *testing.T) {
	descriptor := decodeDescriptor(t, eventAccessorYAML)

	assert.Equal(t, []string{"chat"}, descriptor.EventSurfaces("session_start"))
	assert.Equal(t, map[string]string{"done": "finished"}, descriptor.EventStatusMap("session_start"))
	assert.Equal(t, map[string]string{"cmd": "shell"}, descriptor.EventKindMap("session_start"))
	assert.Equal(t, map[string]string{"bg": "monitor"}, descriptor.EventShellKindMap("session_start"))
	require.NotNil(t, descriptor.EventSteps("session_start"))
	assert.Equal(t, "plan.items", descriptor.EventSteps("session_start").Items)
	require.NotNil(t, descriptor.EventLocations("session_start"))
	assert.Equal(t, "locs", descriptor.EventLocations("session_start").Items)
	require.NotNil(t, descriptor.EventDiffFiles("session_start"))
	assert.Equal(t, "files", descriptor.EventDiffFiles("session_start").Items)
	require.NotNil(t, descriptor.EventPatch("session_start"))
	assert.Equal(t, "diff", descriptor.EventPatch("session_start").Unified)
	require.NotNil(t, descriptor.EventRunningTasks("session_start"))
	assert.Equal(t, "tasks", descriptor.EventRunningTasks("session_start").Items)
}

func TestDescriptor_EventAccessorsOfAnUndeclaredEventAreEmpty(t *testing.T) {
	descriptor := decodeDescriptor(t, eventAccessorYAML)

	assert.Nil(t, descriptor.EventSurfaces("absent"))
	assert.Nil(t, descriptor.EventStatusMap("absent"))
	assert.Nil(t, descriptor.EventKindMap("absent"))
	assert.Nil(t, descriptor.EventShellKindMap("absent"))
	assert.Nil(t, descriptor.EventSteps("absent"))
	assert.Nil(t, descriptor.EventLocations("absent"))
	assert.Nil(t, descriptor.EventDiffFiles("absent"))
	assert.Nil(t, descriptor.EventPatch("absent"))
	assert.Nil(t, descriptor.EventRunningTasks("absent"))
}
