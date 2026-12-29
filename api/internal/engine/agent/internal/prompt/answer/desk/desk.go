package desk

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

const retention = time.Minute

type Desk struct {
	mu     sync.Mutex
	slots  map[string]*slot
	ledger ledgerport.Ledger
	clock  Clock
}

func NewDesk(
	store ledgerport.Ledger,
	clock Clock,
) *Desk {
	return &Desk{slots: map[string]*slot{}, ledger: store, clock: clock}
}

func (d *Desk) Hold(
	asked answer.Prompt,
) answer.Delivery {
	fresh := &slot{prompt: asked, done: make(chan struct{})}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.dropExpiredLocked()
	stale := d.slots[asked.ChoiceID]
	if stale != nil {
		handOverClaim(stale, fresh)
		fresh.displaced = stale
	}
	d.slots[asked.ChoiceID] = fresh
	return delivery{desk: d, held: fresh, stale: stale}
}

func (d *Desk) retire(
	fresh *slot,
	stale *slot,
) {
	if stale == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.releaseLocked(stale)
	fresh.displaced = nil
}

func (d *Desk) withdraw(
	fresh *slot,
	stale *slot,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	current := d.slots[fresh.prompt.ChoiceID] == fresh
	d.releaseLocked(fresh)
	fresh.displaced = nil
	if stale == nil {
		return
	}
	restorable := current && !stale.spent
	if !restorable {
		d.releaseLocked(stale)
		return
	}
	handOverClaim(fresh, stale)
	d.slots[stale.prompt.ChoiceID] = stale
	handOverDecision(fresh, stale)
}

func (d *Desk) releaseLocked(
	held *slot,
) {
	d.forgetLocked(held)
	settle(held, nil)
}

func (d *Desk) Pending(
	choiceID string,
	threadID string,
) (
	asked answer.Prompt,
	waiting bool,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	held, ok := d.slots[choiceID]
	if !ok {
		return answer.Prompt{}, false
	}
	answerable := held.decidedAt.IsZero() && held.prompt.ChatID == threadID
	if !answerable {
		return answer.Prompt{}, false
	}
	return held.prompt, true
}

func (d *Desk) ReleaseRunner(
	runnerID string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, held := range d.slots {
		d.releaseRunnerLocked(held, runnerID)
	}
}

func (d *Desk) releaseRunnerLocked(
	held *slot,
	runnerID string,
) {
	for ; held != nil; held = held.displaced {
		if held.prompt.RunnerID == runnerID {
			d.releaseLocked(held)
		}
	}
}

func (d *Desk) record(
	ctx context.Context,
	held *slot,
	resolution string,
	what string,
) {
	_, err := d.resolveAsk(ctx, held.prompt.ChatID, held.prompt.ChoiceID, resolution, nil, func() bool {
		return d.unheld(held.prompt.ChoiceID)
	})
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
		return prompt.ResolveAsk(st, choiceID, resolution, optionIDs)
	})
	return len(rows) > 0, err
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

func handOverDecision(
	fresh *slot,
	stale *slot,
) {
	if fresh.decidedAt.IsZero() {
		return
	}
	stale.decidedAt = fresh.decidedAt
	settle(stale, fresh.stdout)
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
