package prompt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func (w *Termwait) Sweep(
	ctx context.Context,
) {
	w.sweep(ctx)
}

func (w *Termwait) sweep(
	ctx context.Context,
) bool {
	runners := w.deps.Runners.Started()
	changes, endings := w.fold(ctx, runners)
	for _, change := range changes {
		w.deps.Publish(change.threadID, change.wait)
	}
	for _, ending := range endings {
		w.deps.OnNotice(ctx, ending.runner, ending.notice)
	}
	return len(runners) > 0
}

func (w *Termwait) fold(
	ctx context.Context,
	runners []session.Runner,
) (
	changes []termwaitChange,
	endings []termwaitEnding,
) {
	prev := w.snapshot()
	next := make(map[string]termwaitState, len(runners))
	for _, runner := range runners {
		threadID := runner.CurrentChatID
		if threadID == "" {
			continue
		}
		was := prev[threadID]
		verdict, screen, ends := w.evaluate(ctx, runner, was.screen)
		next[threadID] = termwaitState{screen: screen, published: verdict}
		if !verdict.Equal(was.published) {
			changes = append(changes, termwaitChange{threadID: threadID, wait: verdict})
		}
		if ends {
			endings = append(endings, termwaitEnding{runner: runner, notice: screen.notice})
		}
	}
	changes = append(changes, departed(prev, next)...)
	w.replace(next)
	return changes, endings
}

func departed(
	prev map[string]termwaitState,
	next map[string]termwaitState,
) (
	changes []termwaitChange,
) {
	for threadID, was := range prev {
		_, still := next[threadID]
		if still || !was.published.Waiting {
			continue
		}
		changes = append(changes, termwaitChange{threadID: threadID, wait: transcript.AliasAgentTerminalWait{}})
	}
	return changes
}
