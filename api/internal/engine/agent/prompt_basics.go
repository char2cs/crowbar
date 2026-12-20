package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed"
)

type promptBasics struct {
	desk       *answer.Desk
	sigils     *typed.Marks
	injections *injection.Registry
}

func newPromptBasics(
	ports Ports,
) promptBasics {
	return promptBasics{
		desk:       answer.NewDesk(ports.Ledger, answer.Clock{Now: ports.Now, After: ports.AnswerAfter}),
		sigils:     typed.NewMarks(),
		injections: injection.NewRegistry(),
	}
}
