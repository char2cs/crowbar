package desk

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const retention = time.Minute

type tracking struct {
	mu     sync.Mutex
	slots  map[string]*slot
	ledger port.Ledger
	clock  Clock
}

func (d *tracking) Hold(
	asked port.AnswerPrompt,
) {
	fresh := &slot{prompt: asked, done: make(chan struct{})}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.dropExpiredLocked()
	stale, held := d.slots[asked.ChoiceID]
	if held {
		d.forgetLocked(stale)
		settle(stale, nil)
		handOverClaim(stale, fresh)
	}
	d.slots[asked.ChoiceID] = fresh
}

func (d *tracking) Holds(
	askID string,
) bool {
	_, held := d.held(askID)
	return held
}

func (d *tracking) Pending(
	choiceID string,
	threadID string,
) (
	asked port.AnswerPrompt,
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

func (d *tracking) ReleaseRunner(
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

func (d *tracking) Abandon(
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

func (d *tracking) held(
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

func (d *tracking) discard(
	held *slot,
) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	decided := d.claimableLocked(held)
	d.forgetLocked(held)
	settle(held, nil)
	return decided
}

func (d *tracking) record(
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

func (d *tracking) resolveAsk(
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

func (d *tracking) forgetLocked(
	held *slot,
) {
	current, ok := d.slots[held.prompt.ChoiceID]
	if ok && current == held {
		delete(d.slots, held.prompt.ChoiceID)
	}
	held.spent = true
}

func (d *tracking) dropExpiredLocked() {
	for _, held := range d.slots {
		if d.expiredLocked(held) {
			d.forgetLocked(held)
		}
	}
}

func (d *tracking) expiredLocked(
	held *slot,
) bool {
	if held.decidedAt.IsZero() {
		return false
	}
	return d.clock.Now().Sub(held.decidedAt) >= retention
}

func (d *tracking) claimableLocked(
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

func (d *tracking) Await(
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

func (d *tracking) await(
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

func (d *tracking) expire(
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

func (d *tracking) lapse(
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
	d.forgetLocked(held)
	settle(held, nil)
	return nil, nil, true
}

func (d *tracking) take(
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
