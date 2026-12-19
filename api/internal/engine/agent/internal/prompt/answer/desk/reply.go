package desk

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer/refusal"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func (d *Desk) Answer(
	ctx context.Context,
	threadID string,
	choiceID string,
	stdout []byte,
	optionIDs []string,
) error {
	claim, ok := d.claim(choiceID)
	if !ok {
		return refusal.ErrNotWaiting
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
		return refusal.ErrNotWaiting
	default:
		return refusal.ErrNotPending
	}
}

func (d *Desk) claim(
	choiceID string,
) (
	*claim,
	bool,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	held, ok := d.slots[choiceID]
	if !ok || !openForClaim(held) {
		return nil, false
	}
	held.answering = &claim{slot: held, done: make(chan struct{})}
	return held.answering, true
}

func openForClaim(
	held *slot,
) bool {
	undecided := !held.spent && held.decidedAt.IsZero()
	return undecided && held.answering == nil
}

func (d *Desk) waiting(
	claim *claim,
) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return !claim.slot.spent
}

func (d *Desk) unclaim(
	claim *claim,
) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	endClaim(claim)
	return !claim.slot.spent
}

func endClaim(
	claim *claim,
) {
	if claim.slot.answering == claim {
		claim.slot.answering = nil
	}
	close(claim.done)
}

func (d *Desk) resolve(
	ctx context.Context,
	claim *claim,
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
