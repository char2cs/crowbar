package load_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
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

func rulesOf(report report.Summary) (rules []string) {
	rules = make([]string, 0, len(report.Findings))
	for _, finding := range report.Findings {
		rules = append(rules, finding.Rule)
	}
	return rules
}

func validate(
	raw []byte,
) report.Summary {
	return conform.Validate(raw, svgicon.NewValidator())
}

func minimal(extra string) []byte {
	return []byte("id: mini\nspawn:\n  cmd: mini\n  interactive_required: true\nruntime:\n  transport: hooks\n  hooks: { format: json, delivery: http }\n" + extra)
}
