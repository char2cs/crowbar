package schedule

import (
	"context"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule/internal/timer"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

type wheel struct {
	clock      clock.Clock
	dispatcher timer.Dispatcher
	changed    chan struct{}
	mu         sync.Mutex
	entries    map[extension.ID][]Entry
	open       map[Subject]struct{}
	due        map[dueKey]time.Time
}

func (t *wheel) wake() {
	select {
	case t.changed <- struct{}{}:
	default:
	}
}

func (t *wheel) arm(
	owner extension.ID,
	entry Entry,
	subject Subject,
	now time.Time,
) {
	if entry.While != conditionOf(subject) {
		return
	}
	key := dueKey{extension: owner, entry: entry.ID, subject: subject}
	t.due[key] = now.Add(entry.Every)
}

func conditionOf(
	subject Subject,
) string {
	if subject.ThreadID != "" {
		return WhileThreadOpen
	}
	return WhileSpaceOpen
}

func (t *wheel) disarmExtension(
	owner extension.ID,
) {
	for key := range t.due {
		if key.extension == owner {
			delete(t.due, key)
		}
	}
}

func (t *wheel) Register(
	owner extension.ID,
	entries []Entry,
) error {
	for _, entry := range entries {
		if entry.Every < ceiling.MinScheduleInterval {
			return fault.Invalid{Reason: "schedule " + entry.ID + " fires more than once a minute"}
		}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.disarmExtension(owner)
	t.entries[owner] = entries
	now := t.clock.Now()
	for subject := range t.open {
		for _, entry := range entries {
			t.arm(owner, entry, subject, now)
		}
	}
	t.wake()
	return nil
}

func (t *wheel) Unregister(
	owner extension.ID,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.entries, owner)
	t.disarmExtension(owner)
	t.wake()
}

func (t *wheel) Open(
	subject Subject,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, already := t.open[subject]; already {
		return
	}
	t.open[subject] = struct{}{}
	now := t.clock.Now()
	for owner, entries := range t.entries {
		for _, entry := range entries {
			t.arm(owner, entry, subject, now)
		}
	}
	t.wake()
}

func (t *wheel) Close(
	subject Subject,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.open, subject)
	for key := range t.due {
		if key.subject == subject {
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
		ticks = append(ticks, Tick{Extension: key.extension, Event: event.TimerName(key.entry).String(), Subject: key.subject})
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

func New(
	source clock.Clock,
	dispatcher timer.Dispatcher,
) (
	timers Timers,
) {
	opened := &wheel{
		clock:      source,
		dispatcher: dispatcher,
		changed:    make(chan struct{}, 1),
		entries:    map[extension.ID][]Entry{},
		open:       map[Subject]struct{}{},
		due:        map[dueKey]time.Time{},
	}
	return Timers{Registrar: opened, Opened: opened, Runner: opened}
}
