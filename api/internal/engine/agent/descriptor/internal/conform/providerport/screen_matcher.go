package providerport

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"
)

type ScreenMatcher interface {
	MatchTerminalPrompt(screen string) (provider.TerminalPrompt, bool)
}
