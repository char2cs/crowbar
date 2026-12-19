package continuation

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (t *Table) Disable(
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

func (t *Table) Shutdown() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, w := range t.waits {
		t.settleLocked(w, outcome{err: model.Unavailable{Reason: "engine restarted, retry the call"}})
	}
}
