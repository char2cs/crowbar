package continuation

import (
	"slices"
	"strconv"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const idInfix = "/w-"

func (t *ledger) Pending(
	owner domain.ExtensionID,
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
	owner domain.ExtensionID,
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
