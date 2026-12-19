package continuation

import (
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Table struct {
	clock    clock.Clock
	mu       sync.Mutex
	waits    map[string]*wait
	sequence uint64
}

func New(
	clock clock.Clock,
) *Table {
	return &Table{clock: clock, waits: map[string]*wait{}}
}

func (t *Table) settle(
	w *wait,
	result outcome,
) outcome {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.settleLocked(w, result)
}

func (t *Table) settleLocked(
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

func (t *Table) owned(
	owner domain.ExtensionID,
	id string,
) (
	*wait,
	error,
) {
	w, found := t.waits[id]
	usable := found && w.owner == owner && !w.settled
	if !usable {
		return nil, model.Invalid{Reason: "unknown wait " + id}
	}
	return w, nil
}

func (w *wait) openOn(
	owner domain.ExtensionID,
	topic string,
	now time.Time,
) bool {
	open := !w.settled && !now.After(w.deadline)
	mine := w.owner == owner && w.topic == topic
	return open && mine
}

func (t *Table) Disable(
	owner domain.ExtensionID,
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

func (t *Table) Shutdown() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, w := range t.waits {
		t.settleLocked(w, outcome{err: model.Unavailable{Reason: "engine restarted, retry the call"}})
	}
}
