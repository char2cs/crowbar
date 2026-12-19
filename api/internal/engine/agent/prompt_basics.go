package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer/desk"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/sigil"
)

type promptBasics struct {
	desk       *desk.Desk
	sigils     *sigil.Marks
	injections *injection.Registry
}

func newPromptBasics(
	ports Ports,
) promptBasics {
	return promptBasics{
		desk:       desk.NewDesk(ports.Ledger, desk.Clock{Now: ports.Now, After: ports.AnswerAfter}),
		sigils:     sigil.NewMarks(),
		injections: injection.NewRegistry(),
	}
}
