package conform

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

type ScreenMatcher interface {
	MatchTerminalPrompt(screen string) (terminal.Prompt, bool)
}
