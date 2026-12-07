package schedule

import (
	"context"
	"time"
)

func (t *Timers) Run(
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

func (t *Timers) drainWake() {
	select {
	case <-t.changed:
	default:
	}
}

func (t *Timers) fireDue(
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

func (t *Timers) collectDue() (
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

func (t *Timers) every(
	key dueKey,
) time.Duration {
	for _, entry := range t.entries[key.extension] {
		if entry.ID == key.entry {
			return entry.Every
		}
	}
	return 0
}
