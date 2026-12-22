package text_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/terminal"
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
			d.TerminalNotices = []terminal.NoticeSpec{{Kind: terminal.NoticeUsageLimit, Needle: tc.needle}}
			expectApply(t, d, tc.want)
		})
	}
}

func expectApply(
	t *testing.T,
	d *spec.Descriptor,
	want string,
) {
	t.Helper()
	err := rule.Apply(d)
	if want == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, text.ErrInvalidDescriptor)
	assert.Contains(t, err.Error(), want)
}
