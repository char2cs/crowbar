package prompt

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func (d *AnswerDesk) Answer(
	ctx context.Context,
	threadID string,
	choiceID string,
	stdout []byte,
	optionIDs []string,
) error {
	claim, ok := d.claim(choiceID)
	if !ok {
		return ErrNotWaiting
	}
	recorded, err := d.resolveAsk(ctx, threadID, choiceID, transcript.LedgerResolutionAnswered, optionIDs, func() bool {
		return d.waiting(claim)
	})
	if err == nil && recorded {
		d.resolve(ctx, claim, stdout)
		return nil
	}
	waited := d.unclaim(claim)
	switch {
	case err != nil:
		return fmt.Errorf("prompt: answer: %w", err)
	case !waited:
		return ErrNotWaiting
	default:
		return ErrNotPending
	}
}

func (d *AnswerDesk) claim(
	choiceID string,
) (
	*answerClaim,
	bool,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	held, ok := d.slots[choiceID]
	if !ok || !openForClaim(held) {
		return nil, false
	}
	held.answering = &answerClaim{slot: held, done: make(chan struct{})}
	return held.answering, true
}

func openForClaim(
	held *answerSlot,
) bool {
	undecided := !held.spent && held.decidedAt.IsZero()
	return undecided && held.answering == nil
}

func (d *AnswerDesk) waiting(
	claim *answerClaim,
) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return !claim.slot.spent
}

func (d *AnswerDesk) unclaim(
	claim *answerClaim,
) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	endClaim(claim)
	return !claim.slot.spent
}

func endClaim(
	claim *answerClaim,
) {
	if claim.slot.answering == claim {
		claim.slot.answering = nil
	}
	close(claim.done)
}

func (d *AnswerDesk) resolve(
	ctx context.Context,
	claim *answerClaim,
	stdout []byte,
) {
	d.mu.Lock()
	held := claim.slot
	endClaim(claim)
	handed := !held.spent && held.decidedAt.IsZero()
	if handed {
		held.decidedAt = d.clock.Now()
		settle(held, stdout)
	}
	d.mu.Unlock()
	if !handed {
		slog.WarnContext(ctx, "agent: answer: recorded, but no relay waits on it",
			"chat_id", held.prompt.ChatID, "choice_id", held.prompt.ChoiceID)
	}
}
