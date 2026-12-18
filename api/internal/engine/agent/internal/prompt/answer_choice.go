package prompt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/activity"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type AnswerChoice struct {
	deps AnswerDeps
}

func NewAnswerChoice(
	deps AnswerDeps,
) *AnswerChoice {
	return &AnswerChoice{deps: deps}
}

func (a *AnswerChoice) Answer(
	ctx context.Context,
	threadID string,
	choiceID string,
	optionIDs []string,
	reason string,
	content []byte,
) error {
	if _, err := a.deps.Records.Get(ctx, threadID); err != nil {
		return fmt.Errorf("prompt: answer choice: thread: %w", err)
	}
	held, waiting := a.deps.Desk.Pending(choiceID, threadID)
	if !waiting {
		return ErrNotWaiting
	}
	choice, err := a.pendingChoice(ctx, threadID, choiceID)
	if err != nil {
		return err
	}
	decision, err := Decide(choice, optionIDs, reason, content)
	if err != nil {
		return err
	}
	if !held.Keys.Accepts(decision.Key) {
		return ErrUnexpressible
	}
	stdout, err := a.render(ctx, threadID, held, decision)
	if err != nil {
		return err
	}
	return a.deps.Desk.Answer(ctx, threadID, choiceID, stdout, optionIDs)
}

func (a *AnswerChoice) pendingChoice(
	ctx context.Context,
	threadID string,
	choiceID string,
) (
	activity.Choice,
	error,
) {
	state, err := a.deps.Ledger.State(ctx, threadID)
	if err != nil {
		return activity.Choice{}, fmt.Errorf("prompt: answer choice: pending: %w", err)
	}
	for _, choice := range state.OpenAsks() {
		if choice.ID == choiceID {
			return choice, nil
		}
	}
	return activity.Choice{}, ErrNotPending
}

func (a *AnswerChoice) render(
	ctx context.Context,
	threadID string,
	held port.AnswerPrompt,
	decision answer.Decision,
) (
	[]byte,
	error,
) {
	runner, ok := a.deps.Runners.ByThread(threadID)
	if !ok {
		return nil, fmt.Errorf("prompt: answer choice: runner: %w", fault.ErrNoLiveRunner)
	}
	agent, err := a.deps.Agents.HookAgent(ctx, runner)
	if err != nil {
		return nil, fmt.Errorf("prompt: answer choice: descriptor: %w", err)
	}
	stdout, err := agent.Answers.RenderAnswer(held.Event, held.Raw, decision)
	if err != nil {
		return nil, fmt.Errorf("prompt: answer choice: render: %w", err)
	}
	return stdout, nil
}
