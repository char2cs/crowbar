package schedule

import (
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

const eventPrefix = "timer:"

type Timers struct {
	clock      Clock
	dispatcher Dispatcher
	changed    chan struct{}
	mu         sync.Mutex
	entries    map[extension.ID][]Entry
	open       map[string]struct{}
	due        map[dueKey]time.Time
}

func New(
	clock Clock,
	dispatcher Dispatcher,
) *Timers {
	return &Timers{
		clock:      clock,
		dispatcher: dispatcher,
		changed:    make(chan struct{}, 1),
		entries:    map[extension.ID][]Entry{},
		open:       map[string]struct{}{},
		due:        map[dueKey]time.Time{},
	}
}

func (t *Timers) wake() {
	select {
	case t.changed <- struct{}{}:
	default:
	}
}

func (t *Timers) arm(
	extension extension.ID,
	entry Entry,
	space string,
	now time.Time,
) {
	key := dueKey{extension: extension, entry: entry.ID, space: space}
	t.due[key] = now.Add(entry.Every)
}

func (t *Timers) disarmExtension(
	extension extension.ID,
) {
	for key := range t.due {
		if key.extension == extension {
			delete(t.due, key)
		}
	}
}
