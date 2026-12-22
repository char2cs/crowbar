package task_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/task"
)

func TestInjectedPromptSpec_DecodesFromADescriptorBlock(t *testing.T) {
	descriptor := decodeDescriptor(t, `
id: probe
injected_prompts:
  - kind: task_notification
    needle: "<task-notification>"
  - needle: "<unnamed-injection>"
`)

	require.Len(t, descriptor.InjectedPrompts, 2)
	assert.Equal(t, task.InjectedPromptTaskNotification, descriptor.InjectedPrompts[0].Kind)
	assert.Equal(t, "<task-notification>", descriptor.InjectedPrompts[0].Needle)
	assert.Empty(t, descriptor.InjectedPrompts[1].Kind)
}

func TestInjectedPromptSpec_AbsentBlockDecodesToNothing(t *testing.T) {
	descriptor := decodeDescriptor(t, "id: probe\n")

	assert.Empty(t, descriptor.InjectedPrompts)
}

func TestInjectedPromptSpec_ATaskNotificationReadsItsTaskAndStatus(t *testing.T) {
	descriptor := decodeDescriptor(t, `
injected_prompts:
  - kind: task_notification
    needle: "<task-notification>"
    task_id: { pattern: '<task-id>(?P<v>[^<]+)</task-id>' }
    status:  { pattern: '<status>(?P<v>[^<]+)</status>' }
    status_map: { completed: finished }
`)

	prompt := descriptor.InjectedPrompts[0]
	text := "<task-notification>\n<task-id>t1</task-id>\n<status>completed</status>\n</task-notification>"
	assert.Equal(t, "t1", prompt.TaskID.Find(text))
	assert.Equal(t, "completed", prompt.Status.Find(text))
	assert.Equal(t, map[string]string{"completed": "finished"}, prompt.StatusMap)
}

func TestKnownInjectedPromptKind(t *testing.T) {
	testCases := []struct {
		kind string
		want bool
	}{
		{task.InjectedPromptTaskNotification, true},
		{task.InjectedPromptSubagentResult, true},
		{"", false},
		{"other", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.kind, func(t *testing.T) {
			assert.Equal(t, testCase.want, task.KnownInjectedPromptKind(testCase.kind))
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
