package prompt

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

const (
	answerWaitFallback = 120 * time.Second
	answerWaitCeiling  = 24 * time.Hour
)

func answerWait(
	declared time.Duration,
) time.Duration {
	switch {
	case declared <= 0:
		return answerWaitFallback
	case declared > answerWaitCeiling:
		return answerWaitCeiling
	default:
		return declared
	}
}

func (d *AnswerDesk) Await(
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

func (d *AnswerDesk) await(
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
	case <-d.clock.After(answerWait(held.prompt.Keys.Wait)):
		return d.expire(ctx, held)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (d *AnswerDesk) expire(
	ctx context.Context,
	held *answerSlot,
) (
	[]byte,
	error,
) {
	for {
		stdout, answering, released := d.lapse(held)
		if released {
			d.record(context.WithoutCancel(ctx), held, transcript.LedgerResolutionProceeded, "agent: answer: budget ran out")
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

func (d *AnswerDesk) lapse(
	held *answerSlot,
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

func (d *AnswerDesk) take(
	held *answerSlot,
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
