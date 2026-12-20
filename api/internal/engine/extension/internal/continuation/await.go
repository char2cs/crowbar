package continuation

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (t *ledger) Await(
	ctx context.Context,
	id string,
	limit time.Duration,
) (
	[]byte,
	error,
) {
	w, err := t.claim(id)
	if err != nil {
		return nil, err
	}
	defer t.forget(id)
	remaining := min(w.deadline.Sub(t.clock.Now()), limit)
	select {
	case <-w.done:
		return w.result.value, w.result.err
	case <-t.clock.After(max(remaining, 0)):
		result := t.settle(w, outcome{value: w.onTimeout})
		return result.value, result.err
	case <-ctx.Done():
		result := t.settle(w, outcome{err: fmt.Errorf("continuation: await %s: %w", id, ctx.Err())})
		return result.value, result.err
	}
}

func (t *ledger) claim(
	id string,
) (
	*wait,
	error,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	w, found := t.waits[id]
	if !found {
		return nil, model.Invalid{Reason: "unknown wait " + id}
	}
	return w, nil
}

func (t *ledger) forget(
	id string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.waits, id)
}

func (t *ledger) Complete(
	owner domain.ExtensionID,
	id string,
	value []byte,
) error {
	return t.finish(owner, id, outcome{value: value})
}

func (t *ledger) Fail(
	owner domain.ExtensionID,
	id string,
	reason string,
) error {
	return t.finish(owner, id, outcome{err: model.Failed{Reason: reason}})
}

func (t *ledger) finish(
	owner domain.ExtensionID,
	id string,
	result outcome,
) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	w, err := t.owned(owner, id)
	if err != nil {
		return err
	}
	t.settleLocked(w, result)
	return nil
}
