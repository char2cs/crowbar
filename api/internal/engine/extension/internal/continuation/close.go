package continuation

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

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
		t.settleLocked(w, outcome{err: fault.Unavailable{Reason: "engine restarted, retry the call"}})
	}
}
