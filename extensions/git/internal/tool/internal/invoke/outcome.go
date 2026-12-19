package invoke

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func Done(text string) guest.ToolOutcome {
	return guest.ToolOutcome{Result: guest.ToolResult{Text: text}}
}
