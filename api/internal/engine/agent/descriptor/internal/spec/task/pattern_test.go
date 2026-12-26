package task_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/task"
)

func TestPattern_FindAllReadsEachTaskOutOfThePrompt(t *testing.T) {
	descriptor := decodeDescriptor(t, `
injected_prompts:
  - kind: task_notification
    items:
      - pattern: '- (?P<id>\w+): exit_code=(?P<exit_code>-?\d+)'
      - pattern: 'task (?P<id>\w+) (?P<status>ok|bad)'
`)
	items := descriptor.InjectedPrompts[0].Items
	prompt := "[BATCH 3 done\n- a1: exit_code=3\n- b2: exit_code=0\ntask c3 bad"
	three, zero := 3, 0

	assert.True(t, items[0].Valid())
	assert.Equal(t, []task.Ref{{ID: "a1", ExitCode: &three}, {ID: "b2", ExitCode: &zero}}, items[0].FindAll(prompt))
	assert.Equal(t, []task.Ref{{ID: "c3", Status: "bad"}}, items[1].FindAll(prompt))
	assert.Empty(t, items[1].FindAll("nothing here"))
}

func TestPattern_AnUnloadedPatternNamesNothing(t *testing.T) {
	pattern := task.Pattern{}

	assert.False(t, pattern.Valid())
	assert.Empty(t, pattern.FindAll("task a1 ok"))
}

func TestPattern_RejectsAPatternThatDoesNotLoad(t *testing.T) {
	testCases := []struct {
		name    string
		pattern string
	}{
		{"no id group", "(?P<v>x)"},
		{"invalid syntax", "(?P<id>"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var descriptor spec.Descriptor
			document := "injected_prompts:\n  - items:\n      - pattern: '" + testCase.pattern + "'\n"

			require.Error(t, yaml.Unmarshal([]byte(document), &descriptor))
		})
	}
}
