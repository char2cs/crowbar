package transcript

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
)

const (
	maxTurnBodyChars = 800
	turnBodyIndent   = "  "
	turnTemplate     = "%s: %s\n\n"
)

func Render(
	turns []chat.Turn,
) string {
	var b strings.Builder
	for _, turn := range turns {
		fmt.Fprintf(&b, turnTemplate, turn.Speaker, IndentBody(TruncateBody(turn.Body, maxTurnBodyChars), turnBodyIndent))
	}
	return b.String()
}
