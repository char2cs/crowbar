package rule_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestHasContent_ANeedleNeedsALetterOrDigit(t *testing.T) {
	for _, tc := range []struct {
		name   string
		needle string
		want   string
	}{
		{"letters", "Trust", ""},
		{"digits only", "42", ""},
		{"punctuation only", "!?.", "needle must contain letters or digits"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := valid()
			d.TerminalNotices = []spec.TerminalNoticeSpec{{Kind: spec.TerminalNoticeUsageLimit, Needle: tc.needle}}
			expectApply(t, d, tc.want)
		})
	}
}
