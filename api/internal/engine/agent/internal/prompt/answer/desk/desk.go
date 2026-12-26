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
) (
	keep func(),
	withdraw func(),
) {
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
	return func() { d.retire(fresh, stale) }, func() { d.withdraw(fresh, stale) }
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
	d.record(ctx, held, prompt.ResolutionProceeded, "agent: answer: choice resolved elsewhere")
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
	d.releaseLocked(held)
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
		return prompt.ResolveAsk(st, choiceID, resolution, optionIDs)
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

const (
	waitFallback = 120 * time.Second
	waitCeiling  = 24 * time.Hour
)

func waitFor(
	declared time.Duration,
) time.Duration {
	switch {
	case declared <= 0:
		return waitFallback
	case declared > waitCeiling:
		return waitCeiling
	default:
		return declared
	}
}

func (d *Desk) Await(
	ctx context.Context,
	askID string,
) (
	stdout []byte,
	err error,
) {
	stdout, err = d.await(ctx, askID)
	if err != nil && ctx.Err() != nil {
		d.Abandon(context.WithoutCancel(ctx), askID)
	}
	return stdout, err
}

func (d *Desk) await(
	ctx context.Context,
	askID string,
) (
	[]byte,
	error,
) {
	held, ok := d.held(askID)
	if !ok {
		return nil, nil
	}
	if stdout, claimed := d.take(held); claimed {
		return stdout, nil
	}
	select {
	case <-held.done:
		stdout, _ := d.take(held)
		return stdout, nil
	case <-d.clock.After(waitFor(held.prompt.Keys.Wait)):
		return d.expire(ctx, held)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (d *Desk) expire(
	ctx context.Context,
	held *slot,
) (
	[]byte,
	error,
) {
	for {
		stdout, answering, released := d.lapse(held)
		if released {
			d.record(context.WithoutCancel(ctx), held, prompt.ResolutionProceeded, "agent: answer: budget ran out")
		}
		if answering == nil {
			return stdout, nil
		}
		select {
		case <-answering:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (d *Desk) lapse(
	held *slot,
) (
	stdout []byte,
	answering <-chan struct{},
	released bool,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	switch {
	case d.claimableLocked(held):
		d.forgetLocked(held)
		return held.stdout, nil, false
	case held.answering != nil:
		return nil, held.answering.done, false
	case held.spent:
		return nil, nil, false
	}
	d.releaseLocked(held)
	return nil, nil, true
}

func (d *Desk) take(
	held *slot,
) (
	[]byte,
	bool,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.claimableLocked(held) {
		return nil, false
	}
	d.forgetLocked(held)
	return held.stdout, true
}
