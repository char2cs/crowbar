package termanswer

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	modelterminal "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type answering struct {
	waits    Waits
	byThread func(threadID string) (runner model.Runner, ok bool)
	terminal terminalport.Host
}

func NewAnswerer(
	waits Waits,
	byThread func(threadID string) (runner model.Runner, ok bool),
	terminal terminalport.Host,
) Answerer {
	return &answering{waits: waits, byThread: byThread, terminal: terminal}
}

func (a *answering) Answer(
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

var (
	ErrNoPromptWaiting = fmt.Errorf("%w", problem.New(problem.Conflict, "the provider is no longer waiting on a prompt"))
	ErrNoSuchAnswer    = fmt.Errorf("%w", problem.New(problem.InvalidArgument, "this prompt has no such answer"))
	ErrProviderGone    = fmt.Errorf("%w", problem.New(problem.Conflict, "the provider is no longer running"))
)
