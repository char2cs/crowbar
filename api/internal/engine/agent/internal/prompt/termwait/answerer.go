package termwait

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	modelterminal "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Answerer struct {
	waits    *Watcher
	byThread func(threadID string) (runner model.Runner, ok bool)
	terminal port.Terminal
}

func NewAnswerer(
	waits *Watcher,
	byThread func(threadID string) (runner model.Runner, ok bool),
	terminal port.Terminal,
) *Answerer {
	return &Answerer{waits: waits, byThread: byThread, terminal: terminal}
}

func (a *Answerer) Answer(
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
	runner, ok := a.byThread(threadID)
	if !ok {
		return ErrProviderGone
	}
	if err := a.terminal.Write(ctx, runner.TerminalSession, []byte(keys)); err != nil {
		return fmt.Errorf("prompt: answer terminal wait: write: %w", err)
	}
	return nil
}

func answerKeys(
	wait modelterminal.Wait,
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
