package lifecycle_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
)

const turnStopLine = "  turn_stop: { required: [session_id], in: Stop, map: { session_id: session_id, message: last_assistant_message } }\n"

func TestLifecycleRules_AMissingLifecycleEventIsAnError(t *testing.T) {
	doc := strings.Replace(string(complete("")), turnStopLine, "", 1)

	finding := findingFor(t, validate([]byte(doc)), "events.lifecycle_missing")

	assert.Contains(t, finding.Message, "turn_stop")
	assert.Equal(t, report.SeverityError, finding.Severity)
}

func TestLifecycleRules_ASurfaceThatCannotReceiveALifecycleEventIsAnError(t *testing.T) {
	doc := strings.Replace(string(complete("surfaces:\n  terminal: { channel: hooks, start_here: true }\n")), turnStopLine,
		"  turn_stop:\n    required: [session_id]\n    api: { in: turn/completed, map: { session_id: threadId, message: msg } }\n", 1)

	finding := findingFor(t, validate([]byte(doc)), "events.channel_missing")

	assert.Equal(t, "events.turn_stop", finding.Path)
	assert.Contains(t, finding.Hint, "events.turn_stop.hooks")
}

func TestLifecycleRules_NoPermissionEventIsAWarning(t *testing.T) {
	reportValue := validate(complete(""))

	finding := findingFor(t, reportValue, "events.permission_missing")

	assert.Equal(t, report.SeverityWarning, finding.Severity)
	assert.True(t, reportValue.OK())
}

func findingFor(
	t *testing.T,
	reportValue report.Summary,
	rule string,
) report.Finding {
	t.Helper()
	index := slices.IndexFunc(reportValue.Findings, func(finding report.Finding) bool { return finding.Rule == rule })
	require.GreaterOrEqual(t, index, 0, "no %s finding in %+v", rule, reportValue.Findings)
	return reportValue.Findings[index]
}

func complete(extra string) []byte {
	return minimal(completeLifecycle + extra)
}

func validate(
	raw []byte,
) report.Summary {
	return conform.Validate(raw, svgicon.NewValidator())
}

const completeLifecycle = `hooks_injection:
  - pass_arg: { arg: --hook, value: "{hook_curl} {hook_url}" }
events:
  session_start: { required: [session_id], in: SessionStart, map: { session_id: session_id } }
  user_prompt: { required: [session_id], in: UserPromptSubmit, map: { session_id: session_id, message: prompt } }
  turn_stop: { required: [session_id], in: Stop, map: { session_id: session_id, message: last_assistant_message } }
`
