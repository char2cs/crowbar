package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

type promptBasics struct {
	desk       *prompt.AnswerDesk
	sigils     *prompt.SigilMarks
	injections *prompt.Injections
}

func newPromptBasics(
	ports Ports,
) promptBasics {
	return promptBasics{
		desk:       prompt.NewAnswerDesk(ports.Ledger, prompt.AnswerClock{Now: ports.Now, After: ports.AnswerAfter}),
		sigils:     prompt.NewSigilMarks(),
		injections: prompt.NewInjections(),
	}
}
