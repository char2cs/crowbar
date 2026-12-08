package conform_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

const turnStopLine = "  turn_stop: { required: [session_id], in: Stop, map: { session_id: session_id, message: last_assistant_message } }\n"

func TestLifecycleRules_AMissingLifecycleEventIsAnError(t *testing.T) {
	doc := strings.Replace(string(complete("")), turnStopLine, "", 1)

	finding := findingFor(t, conform.Validate([]byte(doc)), "events.lifecycle_missing")

	assert.Contains(t, finding.Message, "turn_stop")
	assert.Equal(t, conform.SeverityError, finding.Severity)
}

func TestLifecycleRules_ASurfaceThatCannotReceiveALifecycleEventIsAnError(t *testing.T) {
	doc := strings.Replace(string(complete("surfaces:\n  terminal: { channel: hooks, start_here: true }\n")), turnStopLine,
		"  turn_stop:\n    required: [session_id]\n    api: { in: turn/completed, map: { session_id: threadId, message: msg } }\n", 1)

	finding := findingFor(t, conform.Validate([]byte(doc)), "events.channel_missing")

	assert.Equal(t, "events.turn_stop", finding.Path)
	assert.Contains(t, finding.Hint, "events.turn_stop.hooks")
}

func TestLifecycleRules_NoPermissionEventIsAWarning(t *testing.T) {
	report := conform.Validate(complete(""))

	finding := findingFor(t, report, "events.permission_missing")

	assert.Equal(t, conform.SeverityWarning, finding.Severity)
	assert.True(t, report.OK())
}
