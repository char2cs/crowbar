package desk

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
)

type delivery struct {
	desk  *Desk
	held  *slot
	stale *slot
}

func (d delivery) Keep() {
	d.desk.retire(d.held, d.stale)
}

func (d delivery) Withdraw() {
	d.desk.withdraw(d.held, d.stale)
}

func (d delivery) Await(
	ctx context.Context,
) (
	stdout []byte,
	err error,
) {
	stdout, err = d.desk.await(ctx, d.held)
	if err != nil && ctx.Err() != nil {
		d.desk.abandon(context.WithoutCancel(ctx), d.held)
	}
	return stdout, err
}

func (d *Desk) abandon(
	ctx context.Context,
	held *slot,
) {
	if unanswered := d.discard(held); unanswered {
		d.record(ctx, held, prompt.ResolutionProceeded, "agent: answer: choice resolved elsewhere")
	}
}

func (d *Desk) discard(
	held *slot,
) (
	unanswered bool,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	unanswered = !held.spent && held.decidedAt.IsZero()
	d.releaseLocked(held)
	return unanswered
}

func (d *Desk) unheld(
	askID string,
) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	_, held := d.slots[askID]
	return !held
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

func (d *Desk) await(
	ctx context.Context,
	held *slot,
) (
	[]byte,
	error,
) {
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
