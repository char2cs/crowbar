package conform

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type ScreenMatcher interface {
	MatchTerminalPrompt(screen string) (model.TerminalPrompt, bool)
}
