package prompt

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const answerRetention = time.Minute

type AnswerDesk struct {
	mu     sync.Mutex
	slots  map[string]*answerSlot
	ledger port.Ledger
	clock  AnswerClock
}

func NewAnswerDesk(
	store port.Ledger,
	clock AnswerClock,
) *AnswerDesk {
	return &AnswerDesk{slots: map[string]*answerSlot{}, ledger: store, clock: clock}
}

func (d *AnswerDesk) Hold(
	prompt port.AnswerPrompt,
) {
	fresh := &answerSlot{prompt: prompt, done: make(chan struct{})}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.dropExpiredLocked()
	stale, held := d.slots[prompt.ChoiceID]
	if held {
		d.forgetLocked(stale)
		settle(stale, nil)
		handOverClaim(stale, fresh)
	}
	d.slots[prompt.ChoiceID] = fresh
}

func (d *AnswerDesk) Holds(
	askID string,
) bool {
	_, held := d.held(askID)
	return held
}

func (d *AnswerDesk) Pending(
	choiceID string,
	threadID string,
) (
	prompt port.AnswerPrompt,
	waiting bool,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	held, ok := d.slots[choiceID]
	if !ok {
		return port.AnswerPrompt{}, false
	}
	answerable := held.decidedAt.IsZero() && held.prompt.ChatID == threadID
	if !answerable {
		return port.AnswerPrompt{}, false
	}
	return held.prompt, true
}

func (d *AnswerDesk) ReleaseRunner(
	runnerID string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, held := range d.slots {
		if held.prompt.RunnerID != runnerID {
			continue
		}
		d.forgetLocked(held)
		settle(held, nil)
	}
}

func (d *AnswerDesk) Abandon(
	ctx context.Context,
	askID string,
) {
	held, ok := d.held(askID)
	if !ok {
		return
	}
	if decided := d.discard(held); decided {
		return
	}
	d.record(ctx, held, transcript.LedgerResolutionProceeded, "agent: answer: choice resolved elsewhere")
}

func (d *AnswerDesk) held(
	askID string,
) (
	held *answerSlot,
	ok bool,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.dropExpiredLocked()
	held, ok = d.slots[askID]
	return held, ok
}

func (d *AnswerDesk) discard(
	held *answerSlot,
) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	decided := d.claimableLocked(held)
	d.forgetLocked(held)
	settle(held, nil)
	return decided
}

func (d *AnswerDesk) record(
	ctx context.Context,
	held *answerSlot,
	resolution string,
	what string,
) {
	_, err := d.resolveAsk(ctx, held.prompt.ChatID, held.prompt.ChoiceID, resolution, nil, permitted)
	if err != nil && !errors.Is(err, context.Canceled) {
		slog.WarnContext(ctx, what, "chat_id", held.prompt.ChatID, "choice_id", held.prompt.ChoiceID, "err", err)
	}
}

func (d *AnswerDesk) resolveAsk(
	ctx context.Context,
	threadID string,
	choiceID string,
	resolution string,
	optionIDs []string,
	permit func() bool,
) (
	resolved bool,
	err error,
) {
	rows, _, err := d.ledger.Do(ctx, threadID, func(
		st transcript.AliasLedgerState,
	) (
		[]transcript.AliasLedgerRow,
		error,
	) {
		if !permit() {
			return nil, nil
		}
		return transcript.LedgerResolveAsk(st, choiceID, resolution, optionIDs)
	})
	return len(rows) > 0, err
}

func permitted() bool {
	return true
}

func settle(
	held *answerSlot,
	stdout []byte,
) {
	held.once.Do(func() {
		held.stdout = stdout
		close(held.done)
	})
}

func handOverClaim(
	stale *answerSlot,
	fresh *answerSlot,
) {
	pending := stale.answering
	if pending == nil {
		return
	}
	stale.answering, fresh.answering, pending.slot = nil, pending, fresh
}

func (d *AnswerDesk) forgetLocked(
	held *answerSlot,
) {
	current, ok := d.slots[held.prompt.ChoiceID]
	if ok && current == held {
		delete(d.slots, held.prompt.ChoiceID)
	}
	held.spent = true
}

func (d *AnswerDesk) dropExpiredLocked() {
	for _, held := range d.slots {
		if d.expiredLocked(held) {
			d.forgetLocked(held)
		}
	}
}

func (d *AnswerDesk) expiredLocked(
	held *answerSlot,
) bool {
	if held.decidedAt.IsZero() {
		return false
	}
	return d.clock.Now().Sub(held.decidedAt) >= answerRetention
}

func (d *AnswerDesk) claimableLocked(
	held *answerSlot,
) bool {
	decided := !held.spent && !held.decidedAt.IsZero()
	return decided && !d.expiredLocked(held)
}
