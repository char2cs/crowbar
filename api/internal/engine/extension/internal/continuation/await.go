package continuation

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func (t *Table) Await(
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

func (t *Table) claim(
	id string,
) (
	*wait,
	error,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	w, found := t.waits[id]
	if !found {
		return nil, fault.Invalid{Reason: "unknown wait " + id}
	}
	return w, nil
}

func (t *Table) forget(
	id string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.waits, id)
}
