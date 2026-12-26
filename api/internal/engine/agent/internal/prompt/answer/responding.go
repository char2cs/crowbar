package answer

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/activity"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	answerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
)

type responding struct {
	deps Deps
}

func NewResponder(
	deps Deps,
) Responder {
	return &responding{deps: deps}
}

func (a *responding) Answer(
	ctx context.Context,
	threadID string,
	choiceID string,
	optionIDs []string,
	reason string,
	content []byte,
) error {
	if _, err := a.deps.Record(ctx, threadID); err != nil {
		return fmt.Errorf("prompt: answer choice: thread: %w", err)
	}
	held, waiting := a.deps.Desk.Pending(choiceID, threadID)
	if !waiting {
		return answer.ErrNotWaiting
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
		return answer.ErrUnexpressible
	}
	stdout, err := a.render(ctx, threadID, held, decision)
	if err != nil {
		return err
	}
	return a.deps.Desk.Answer(ctx, threadID, choiceID, stdout, optionIDs)
}

func (a *responding) pendingChoice(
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
	return activity.Choice{}, answer.ErrNotPending
}

func (a *responding) render(
	ctx context.Context,
	threadID string,
	held answerport.Prompt,
	decision answer.Decision,
) (
	[]byte,
	error,
) {
	runner, ok := a.deps.ByThread(threadID)
	if !ok {
		return nil, fmt.Errorf("prompt: answer choice: runner: %w", record.ErrNoLiveRunner)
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
