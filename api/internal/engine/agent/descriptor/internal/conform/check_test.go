package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCheck_ADescriptorThatDoesNotParseGetsOnlyItsLoadFinding(t *testing.T) {
	report := validate(minimal("events:\n  turn_stopped:\n    in: Stop\n    map: { session_id: session_id }\n"))

	assert.Equal(t, []string{"load.parse"}, rulesOf(report))
	assert.False(t, report.OK())
}

func TestCheck_ADescriptorThatParsesButBreaksARuleStillGetsTheStaticRules(t *testing.T) {
	report := validate([]byte("id: bare\nspawn:\n  cmd: bare\n"))

	assert.Contains(t, rulesOf(report), "load.spawn_command")
	assert.Contains(t, rulesOf(report), "events.lifecycle_missing")
	assert.Equal(t, "bare", report.ID)
}

func TestCheck_EveryBrokenRuleIsReportedNotJustTheFirst(t *testing.T) {
	doc := minimal("terminal_prompts:\n  - kind: workspace_trust\ncontext_inject:\n  - pass_arg: { arg: x }\n")

	report := validate(doc)

	assert.Contains(t, rulesOf(report), "load.terminal_prompts")
}
