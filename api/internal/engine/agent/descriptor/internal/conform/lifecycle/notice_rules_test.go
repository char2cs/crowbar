package lifecycle_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
)

func TestNoticeRules_ANoticeWithoutAnAnchorIsAnError(t *testing.T) {
	doc := "terminal_notices:\n  - kind: usage_limit\n    needle: \"limit reached\"\n    ends_turn: true\n"

	finding := findingFor(t, validate(minimal(doc)), "terminal_notices.anchor_missing")

	assert.Equal(t, report.SeverityError, finding.Severity)
	assert.Equal(t, "terminal_notices[0]", finding.Path)
	assert.Positive(t, finding.Line)
}

func TestNoticeRules_AnAnchoredNoticeIsAccepted(t *testing.T) {
	doc := "terminal_notices:\n  - kind: usage_limit\n    anchor: \"!\"\n    needle: \"limit reached\"\n    ends_turn: true\n"

	assert.NotContains(t, rulesOf(validate(minimal(doc))), "terminal_notices.anchor_missing")
}

func minimal(extra string) []byte {
	return []byte("id: mini\nspawn:\n  cmd: mini\n  interactive_required: true\nruntime:\n  transport: hooks\n  hooks: { format: json, delivery: http }\n" + extra)
}

func rulesOf(summary report.Summary) (rules []string) {
	rules = make([]string, 0, len(summary.Findings))
	for _, finding := range summary.Findings {
		rules = append(rules, finding.Rule)
	}
	return rules
}
