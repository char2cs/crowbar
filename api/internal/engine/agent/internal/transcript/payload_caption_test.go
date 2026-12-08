package transcript_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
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
			c := liveChatRows(t)
			c.typed("go")
			failed := toolEvent(model.HookToolFail, "t1", "Bash")
			failed.Tool.Error = text

			rows, _ := c.mapped(failed, hooksSource())

			caption := bodyOf[ledger.ToolCall](t, rows[0]).Error
			assert.LessOrEqual(t, len(caption), 2<<10)
			assert.True(t, utf8.ValidString(caption))
			assert.True(t, strings.HasPrefix(text, caption))
		})
	}
}
