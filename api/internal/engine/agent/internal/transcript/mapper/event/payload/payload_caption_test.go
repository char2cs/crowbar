package payload_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func TestPayloadCaption_AnErrorLongerThanTheBoundIsCutOnACharacterBoundary(
	t *testing.T,
) {
	for name, text := range map[string]string{
		"ascii":        strings.Repeat("x", 3000),
		"multi-byte":   strings.Repeat("é", 3000),
		"three-byte":   strings.Repeat("€", 3000),
		"short enough": "short",
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			c := LiveChatRows(t)
			c.Typed("go")
			failed := ToolEvent(canonical.HookToolFail, "t1", "Bash")
			failed.Tool.Error = text

			rows, _ := c.Mapped(failed, HooksSource())

			caption := BodyOf[session.ToolCall](t, rows[0]).Error
			assert.LessOrEqual(t, len(caption), 2<<10)
			assert.True(t, utf8.ValidString(caption))
			assert.True(t, strings.HasPrefix(text, caption))
		})
	}
}
