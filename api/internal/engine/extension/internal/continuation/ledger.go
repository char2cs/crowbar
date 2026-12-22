package continuation

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

type ledger struct {
	clock    clock.Clock
	mu       sync.Mutex
	waits    map[string]*wait
	sequence uint64
}

func (t *ledger) settle(
	w *wait,
	result outcome,
) outcome {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.settleLocked(w, result)
}

func (t *ledger) settleLocked(
	w *wait,
	result outcome,
) outcome {
	if w.settled {
		return w.result
	}
	w.settled = true
	w.result = result
	close(w.done)
	return result
}

func (t *ledger) owned(
	owner extension.ID,
	id string,
) (
	*wait,
	error,
) {
	w, found := t.waits[id]
	usable := found && w.owner == owner && !w.settled
	if !usable {
		return nil, fault.Invalid{Reason: "unknown wait " + id}
	}
	return w, nil
}

func (t *ledger) Disable(
	owner extension.ID,
	name string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, w := range t.waits {
		if w.owner == owner {
			t.settleLocked(w, outcome{err: Off{Extension: name}})
		}
	}
}

func (t *ledger) Shutdown() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, w := range t.waits {
		t.settleLocked(w, outcome{err: fault.Unavailable{Reason: "engine restarted, retry the call"}})
	}
}

func New(
	timer clock.Clock,
) Table {
	opened := &ledger{clock: timer, waits: map[string]*wait{}}
	return Table{Waiter: opened, Settler: opened, Closer: opened}
}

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
		return nil, fault.Invalid{Reason: "unknown wait " + id}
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
	owner extension.ID,
	id string,
	value []byte,
) error {
	return t.finish(owner, id, outcome{value: value})
}

func (t *ledger) Fail(
	owner extension.ID,
	id string,
	reason string,
) error {
	return t.finish(owner, id, outcome{err: fault.Failed{Reason: reason}})
}

func (t *ledger) finish(
	owner extension.ID,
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

const idInfix = "/w-"

func (t *ledger) Pending(
	owner extension.ID,
	timeout time.Duration,
	onTimeout []byte,
	topic string,
) string {
	now := t.clock.Now()
	t.mu.Lock()
	defer t.mu.Unlock()
	t.prune(now)
	t.sequence++
	id := owner.String() + idInfix + strconv.FormatUint(t.sequence, 10)
	t.waits[id] = &wait{
		owner:     owner,
		topic:     topic,
		onTimeout: onTimeout,
		deadline:  now.Add(timeout),
		done:      make(chan struct{}),
	}
	return id
}

func (t *ledger) prune(
	now time.Time,
) {
	for id, w := range t.waits {
		if now.After(w.deadline) {
			t.settleLocked(w, outcome{value: w.onTimeout})
			delete(t.waits, id)
		}
	}
}

func (t *ledger) List(
	owner extension.ID,
	topic string,
) (
	ids []string,
) {
	now := t.clock.Now()
	t.mu.Lock()
	defer t.mu.Unlock()
	ids = []string{}
	for id, w := range t.waits {
		if w.openOn(owner, topic, now) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}
