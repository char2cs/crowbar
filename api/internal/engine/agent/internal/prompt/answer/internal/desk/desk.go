package desk

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelprompt "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const retention = time.Minute

type Desk struct {
	mu     sync.Mutex
	slots  map[string]*slot
	ledger port.Ledger
	clock  Clock
}

func NewDesk(
	store port.Ledger,
	clock Clock,
) *Desk {
	return &Desk{slots: map[string]*slot{}, ledger: store, clock: clock}
}

func (d *Desk) Hold(
	prompt port.AnswerPrompt,
) {
	fresh := &slot{prompt: prompt, done: make(chan struct{})}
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

func (d *Desk) Holds(
	askID string,
) bool {
	_, held := d.held(askID)
	return held
}

func (d *Desk) Pending(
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

func (d *Desk) ReleaseRunner(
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

func (d *Desk) Abandon(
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
	d.record(ctx, held, modelprompt.ResolutionProceeded, "agent: answer: choice resolved elsewhere")
}

func (d *Desk) held(
	askID string,
) (
	held *slot,
	ok bool,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.dropExpiredLocked()
	held, ok = d.slots[askID]
	return held, ok
}

func (d *Desk) discard(
	held *slot,
) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	decided := d.claimableLocked(held)
	d.forgetLocked(held)
	settle(held, nil)
	return decided
}

func (d *Desk) record(
	ctx context.Context,
	held *slot,
	resolution string,
	what string,
) {
	_, err := d.resolveAsk(ctx, held.prompt.ChatID, held.prompt.ChoiceID, resolution, nil, permitted)
	if err != nil && !errors.Is(err, context.Canceled) {
		slog.WarnContext(ctx, what, "chat_id", held.prompt.ChatID, "choice_id", held.prompt.ChoiceID, "err", err)
	}
}

func (d *Desk) resolveAsk(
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
		st modelledger.State,
	) (
		[]modelledger.Row,
		error,
	) {
		if !permit() {
			return nil, nil
		}
		return modelprompt.ResolveAsk(st, choiceID, resolution, optionIDs)
	})
	return len(rows) > 0, err
}

func permitted() bool {
	return true
}

func settle(
	held *slot,
	stdout []byte,
) {
	held.once.Do(func() {
		held.stdout = stdout
		close(held.done)
	})
}

func handOverClaim(
	stale *slot,
	fresh *slot,
) {
	pending := stale.answering
	if pending == nil {
		return
	}
	stale.answering, fresh.answering, pending.slot = nil, pending, fresh
}

func (d *Desk) forgetLocked(
	held *slot,
) {
	current, ok := d.slots[held.prompt.ChoiceID]
	if ok && current == held {
		delete(d.slots, held.prompt.ChoiceID)
	}
	held.spent = true
}

func (d *Desk) dropExpiredLocked() {
	for _, held := range d.slots {
		if d.expiredLocked(held) {
			d.forgetLocked(held)
		}
	}
}

func (d *Desk) expiredLocked(
	held *slot,
) bool {
	if held.decidedAt.IsZero() {
		return false
	}
	return d.clock.Now().Sub(held.decidedAt) >= retention
}

func (d *Desk) claimableLocked(
	held *slot,
) bool {
	decided := !held.spent && !held.decidedAt.IsZero()
	return decided && !d.expiredLocked(held)
}
