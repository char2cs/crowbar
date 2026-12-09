package mapping_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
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

type kindOrigin struct {
	byPrefix map[string]string
}

func (o kindOrigin) MatchInjectedPrompt(prompt string) (
	origin model.InjectedPrompt,
	matched bool,
) {
	for prefix, kind := range o.byPrefix {
		if strings.HasPrefix(prompt, prefix) {
			return model.InjectedPrompt{Kind: kind, Needle: prefix}, true
		}
	}
	return model.InjectedPrompt{}, false
}

func handBackParse(
	t *testing.T,
	declared string,
	message string,
) model.CanonicalEvent {
	t.Helper()
	var prompts []descriptor.InjectedPromptSpec
	require.NoError(t, yaml.Unmarshal([]byte(declared), &prompts))
	d := probeDescriptor(map[string]map[string]string{
		descriptor.HookUserPrompt:     {"message": "prompt", "session_id": "session_id", "turn_id": "turn"},
		descriptor.HookSubagentResult: {},
	})
	d.InjectedPrompts = prompts
	origin := kindOrigin{byPrefix: map[string]string{
		"[hand-back]": descriptor.InjectedPromptSubagentResult,
		"<task>":      descriptor.InjectedPromptTaskNotification,
	}}
	event, err := mapping.Inbound{Descriptor: d, Origin: origin}.Parse(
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
	assert.Equal(t, &model.SubagentEvent{ID: "agent1", Status: "ok", Result: "PONG"}, event.Subagent)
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
	assert.Equal(t, []model.ShellEvent{
		{ID: "a1", Status: "completed", ExitCode: &exitZero, Summary: "ended", Note: "hello"},
		{ID: "b2", Status: "failed", ExitCode: &exitThree, Summary: "ended", Note: "hello"},
	}, event.Shells)
}

func TestInbound_ATaskNotificationNamingOneTaskIdReportsThatShell(t *testing.T) {
	event := handBackParse(t, singleTaskYAML, "<task> id=z9 status=killed")

	assert.Equal(t, []model.ShellEvent{{ID: "z9", Status: "killed"}}, event.Shells)
}

func TestInbound_AUserPromptThatMatchesNoInjectedDocumentIsUntouched(t *testing.T) {
	event := handBackParse(t, injectedPromptsYAML, "say hi")

	assert.Equal(t, "say hi", event.Message)
	assert.Empty(t, event.Shells)
	assert.Nil(t, event.Subagent)
}
