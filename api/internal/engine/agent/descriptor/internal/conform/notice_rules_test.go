package conform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

func TestNoticeRules_ANoticeWithoutAnAnchorIsAnError(t *testing.T) {
	doc := "terminal_notices:\n  - kind: usage_limit\n    needle: \"limit reached\"\n    ends_turn: true\n"

	finding := findingFor(t, conform.Validate(minimal(doc)), "terminal_notices.anchor_missing")

	assert.Equal(t, conform.SeverityError, finding.Severity)
	assert.Equal(t, "terminal_notices[0]", finding.Path)
	assert.Positive(t, finding.Line)
}

func TestNoticeRules_AnAnchoredNoticeIsAccepted(t *testing.T) {
	doc := "terminal_notices:\n  - kind: usage_limit\n    anchor: \"!\"\n    needle: \"limit reached\"\n    ends_turn: true\n"

	assert.NotContains(t, rulesOf(conform.Validate(minimal(doc))), "terminal_notices.anchor_missing")
}
