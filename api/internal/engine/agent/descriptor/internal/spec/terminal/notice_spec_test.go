package terminal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/terminal"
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
	assert.Equal(t, terminal.NoticeUsageLimit, descriptor.TerminalNotices[0].Kind)
	assert.Equal(t, "You've hit your usage limit", descriptor.TerminalNotices[0].Needle)
	assert.True(t, descriptor.TerminalNotices[0].EndsTurn)
	assert.False(t, descriptor.TerminalNotices[1].EndsTurn)
}

func TestKnownNoticeKind(t *testing.T) {
	assert.True(t, terminal.KnownNoticeKind(terminal.NoticeUsageLimit))
	assert.False(t, terminal.KnownNoticeKind("other"))
}

func decodeDescriptor(
	t *testing.T,
	document string,
) (descriptor spec.Descriptor) {
	t.Helper()
	require.NoError(t, yaml.Unmarshal([]byte(document), &descriptor))
	return descriptor
}
