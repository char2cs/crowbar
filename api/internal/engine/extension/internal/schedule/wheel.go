package schedule

import (
	"context"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const eventPrefix = "timer:"

type wheel struct {
	clock      clock.Clock
	dispatcher Dispatcher
	changed    chan struct{}
	mu         sync.Mutex
	entries    map[domain.ExtensionID][]Entry
	open       map[string]struct{}
	due        map[dueKey]time.Time
}

func (t *wheel) wake() {
	select {
	case t.changed <- struct{}{}:
	default:
	}
}

func (t *wheel) arm(
	extension domain.ExtensionID,
	entry Entry,
	space string,
	now time.Time,
) {
	key := dueKey{extension: extension, entry: entry.ID, space: space}
	t.due[key] = now.Add(entry.Every)
}

func (t *wheel) disarmExtension(
	extension domain.ExtensionID,
) {
	for key := range t.due {
		if key.extension == extension {
			delete(t.due, key)
		}
	}
}

func (t *wheel) Register(
	extension domain.ExtensionID,
	entries []Entry,
) error {
	for _, entry := range entries {
		if entry.Every < model.MinScheduleInterval {
			return model.Invalid{Reason: "schedule " + entry.ID + " fires more than once a minute"}
		}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.disarmExtension(extension)
	t.entries[extension] = entries
	now := t.clock.Now()
	for space := range t.open {
		for _, entry := range entries {
			t.arm(extension, entry, space, now)
		}
	}
	t.wake()
	return nil
}

func (t *wheel) Unregister(
	extension domain.ExtensionID,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.entries, extension)
	t.disarmExtension(extension)
	t.wake()
}

func (t *wheel) Open(
	space string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, already := t.open[space]; already {
		return
	}
	t.open[space] = struct{}{}
	now := t.clock.Now()
	for extension, entries := range t.entries {
		for _, entry := range entries {
			t.arm(extension, entry, space, now)
		}
	}
	t.wake()
}

func (t *wheel) Close(
	space string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.open, space)
	for key := range t.due {
		if key.space == space {
			delete(t.due, key)
		}
	}
	t.wake()
}

func (t *wheel) Run(
	ctx context.Context,
) {
	for {
		t.drainWake()
		wait, pending := t.fireDue(ctx)
		var next <-chan time.Time
		if pending {
			next = t.clock.After(wait)
		}
		select {
		case <-ctx.Done():
			return
		case <-next:
		case <-t.changed:
		}
	}
}

func (t *wheel) drainWake() {
	select {
	case <-t.changed:
	default:
	}
}

func (t *wheel) fireDue(
	ctx context.Context,
) (
	wait time.Duration,
	pending bool,
) {
	ticks, wait, pending := t.collectDue()
	for _, tick := range ticks {
		t.dispatcher.Dispatch(ctx, tick)
	}
	return wait, pending
}

func (t *wheel) collectDue() (
	ticks []Tick,
	wait time.Duration,
	pending bool,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.clock.Now()
	for key, at := range t.due {
		if at.After(now) {
			continue
		}
		ticks = append(ticks, Tick{Extension: key.extension, Event: eventPrefix + key.entry, SpaceID: key.space})
		t.due[key] = now.Add(t.every(key))
	}
	for _, at := range t.due {
		remaining := at.Sub(now)
		if !pending || remaining < wait {
			wait = remaining
		}
		pending = true
	}
	return ticks, wait, pending
}

func (t *wheel) every(
	key dueKey,
) time.Duration {
	for _, entry := range t.entries[key.extension] {
		if entry.ID == key.entry {
			return entry.Every
		}
	}
	return 0
}

type dueKey struct {
	extension domain.ExtensionID
	entry     string
	space     string
}
