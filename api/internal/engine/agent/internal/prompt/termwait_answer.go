package prompt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type TermwaitAnswer struct {
	waits    *Termwait
	runners  Runners
	terminal port.Terminal
}

func NewTermwaitAnswer(
	waits *Termwait,
	runners Runners,
	terminal port.Terminal,
) *TermwaitAnswer {
	return &TermwaitAnswer{waits: waits, runners: runners, terminal: terminal}
}

func (a *TermwaitAnswer) Answer(
	ctx context.Context,
	threadID string,
	answerID string,
) error {
	wait := a.waits.Wait(threadID)
	if !wait.Waiting {
		return ErrNoPromptWaiting
	}
	keys, found := answerKeys(wait, answerID)
	if !found {
		return fmt.Errorf("%w: %q", ErrNoSuchAnswer, answerID)
	}
	runner, ok := a.runners.ByThread(threadID)
	if !ok {
		return ErrProviderGone
	}
	if err := a.terminal.Write(ctx, runner.TerminalSession, []byte(keys)); err != nil {
		return fmt.Errorf("prompt: answer terminal wait: write: %w", err)
	}
	return nil
}

func answerKeys(
	wait transcript.AliasAgentTerminalWait,
	answerID string,
) (
	keys string,
	found bool,
) {
	for _, answer := range wait.Answers {
		if answer.ID == answerID {
			return answer.Keys, true
		}
	}
	return "", false
}
