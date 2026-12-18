package schedule

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (t *Timers) Register(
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

func (t *Timers) Unregister(
	extension domain.ExtensionID,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.entries, extension)
	t.disarmExtension(extension)
	t.wake()
}

func (t *Timers) Open(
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

func (t *Timers) Close(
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
