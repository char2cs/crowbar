package schedule

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func (t *Timers) Register(
	extension domain.ExtensionID,
	entries []Entry,
) error {
	for _, entry := range entries {
		if entry.Every < ceiling.MinScheduleInterval {
			return fault.Invalid{Reason: "schedule " + entry.ID + " fires more than once a minute"}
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
