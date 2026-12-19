package transcript

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
)

func RenderTurns(
	turns []chat.LedgerTurn,
) string {
	var b strings.Builder
	for _, t := range turns {
		b.WriteString(speaker(t))
		b.WriteString(": ")
		b.WriteString(t.Text)
		b.WriteString("\n\n")
	}
	return b.String()
}
