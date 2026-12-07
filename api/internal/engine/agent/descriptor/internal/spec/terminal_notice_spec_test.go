package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestTerminalNoticeSpec_DecodesTheDeclaredShape(t *testing.T) {
	descriptor := decodeDescriptor(t, `
terminal_notices:
  - kind: usage_limit
    needle: "You've hit your usage limit"
    ends_turn: true
  - kind: usage_limit
    needle: "informational"
`)

	require.Len(t, descriptor.TerminalNotices, 2)
	assert.Equal(t, spec.TerminalNoticeUsageLimit, descriptor.TerminalNotices[0].Kind)
	assert.Equal(t, "You've hit your usage limit", descriptor.TerminalNotices[0].Needle)
	assert.True(t, descriptor.TerminalNotices[0].EndsTurn)
	assert.False(t, descriptor.TerminalNotices[1].EndsTurn)
}

func TestKnownTerminalNoticeKind(t *testing.T) {
	assert.True(t, spec.KnownTerminalNoticeKind(spec.TerminalNoticeUsageLimit))
	assert.False(t, spec.KnownTerminalNoticeKind("other"))
}
