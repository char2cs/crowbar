package inboundcore_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const injectedPromptsYAML = `
- kind: subagent_result
  needle: "[hand-back]"
  scope_id: {pattern: 'scope=(?P<v>\w+)'}
  status: {pattern: 'status=(?P<v>\w+)'}
  result: {pattern: '(?s)result=(?P<v>.*)$'}
- kind: task_notification
  needle: "<task>"
  summary: {pattern: 'summary=(?P<v>\w+)'}
  event: {pattern: 'note=(?P<v>\w+)'}
  status_map: {done: completed}
  items:
    - pattern: 'task (?P<id>\w+) (?P<status>\w+) (?P<exit_code>\d+)'
`

const singleTaskYAML = `
- kind: task_notification
  needle: "<task>"
  task_id: {pattern: 'id=(?P<v>\w+)'}
  status: {pattern: 'status=(?P<v>\w+)'}
`

type specOrigin struct {
	byPrefix map[string]descriptor.InjectedPromptSpec
}

func (o specOrigin) MatchInjectedPrompt(prompt string) (
	spec descriptor.InjectedPromptSpec,
	matched bool,
) {
	for prefix, declared := range o.byPrefix {
		if strings.HasPrefix(prompt, prefix) {
			return declared, true
		}
	}
	return descriptor.InjectedPromptSpec{}, false
}

func handBackParse(
	t *testing.T,
	declared string,
	message string,
) canonical.Event {
	t.Helper()
	var prompts []descriptor.InjectedPromptSpec
	require.NoError(t, yaml.Unmarshal([]byte(declared), &prompts))
	d := probeDescriptor(map[string]map[string]string{
		descriptor.HookUserPrompt:     {"message": "prompt", "session_id": "session_id", "turn_id": "turn"},
		descriptor.HookSubagentResult: {},
	})
	d.InjectedPrompts = prompts
	origin := specOrigin{byPrefix: map[string]descriptor.InjectedPromptSpec{}}
	for _, p := range prompts {
		origin.byPrefix[p.Needle] = p
	}
	event, err := inboundcore.NewCore(d, origin).Parse(
		descriptor.HookUserPrompt,
		[]byte(`{"prompt":`+quote(message)+`,"session_id":"s1","turn":"t1"}`),
		descriptor.ChannelHooks,
	)
	require.NoError(t, err)
	return event
}

func quote(text string) string {
	return `"` + strings.NewReplacer("\n", `\n`, `"`, `\"`).Replace(text) + `"`
}

func TestInbound_ASubagentHandBackBecomesASubagentResult(t *testing.T) {
	event := handBackParse(t, injectedPromptsYAML, "[hand-back] scope=agent1 status=ok result= PONG \n")

	assert.Equal(t, descriptor.HookSubagentResult, event.Kind)
	assert.Equal(t, "s1", event.SessionID)
	assert.Equal(t, "t1", event.TurnID)
	assert.Empty(t, event.Message)
	assert.Equal(t, &subagent.Event{ID: "agent1", Status: "ok", Result: "PONG"}, event.Subagent)
}

func TestInbound_AHandBackNamingNoScopeStaysAUserPrompt(t *testing.T) {
	event := handBackParse(t, injectedPromptsYAML, "[hand-back] status=ok")

	assert.Equal(t, descriptor.HookUserPrompt, event.Kind)
	assert.Nil(t, event.Subagent)
}

func TestInbound_ATaskNotificationListsEveryEndedShell(t *testing.T) {
	event := handBackParse(t, injectedPromptsYAML, "<task> summary=ended note=hello task a1 done 0 task b2 failed 3")

	exitZero, exitThree := 0, 3
	assert.Equal(t, descriptor.HookUserPrompt, event.Kind)
	assert.Equal(t, []canonical.ShellEvent{
		{ID: "a1", Status: "completed", ExitCode: &exitZero, Summary: "ended", Note: "hello"},
		{ID: "b2", Status: "failed", ExitCode: &exitThree, Summary: "ended", Note: "hello"},
	}, event.Shells)
}

func TestInbound_ATaskNotificationNamingOneTaskIdReportsThatShell(t *testing.T) {
	event := handBackParse(t, singleTaskYAML, "<task> id=z9 status=killed")

	assert.Equal(t, []canonical.ShellEvent{{ID: "z9", Status: "killed"}}, event.Shells)
}

func TestInbound_ASecondSpecOfTheSameKindIsTheOneThatMatched(t *testing.T) {
	const declared = `
- kind: subagent_result
  needle: "[first]"
  scope_id: {pattern: 'first=(?P<v>\w+)'}
  status: {pattern: 'status=(?P<v>\w+)'}
  result: {pattern: '(?s)result=(?P<v>.*)$'}
- kind: subagent_result
  needle: "[second]"
  scope_id: {pattern: 'second=(?P<v>\w+)'}
  status: {pattern: 'status=(?P<v>\w+)'}
  result: {pattern: '(?s)result=(?P<v>.*)$'}
`
	event := handBackParse(t, declared, "[second] second=agent2 first=wrong status=ok result=done")

	assert.Equal(t, descriptor.HookSubagentResult, event.Kind)
	assert.Equal(t, &subagent.Event{ID: "agent2", Status: "ok", Result: "done"}, event.Subagent)
}

func TestInbound_AUserPromptThatMatchesNoInjectedDocumentIsUntouched(t *testing.T) {
	event := handBackParse(t, injectedPromptsYAML, "say hi")

	assert.Equal(t, "say hi", event.Message)
	assert.Empty(t, event.Shells)
	assert.Nil(t, event.Subagent)
}
