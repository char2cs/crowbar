package continuation

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (t *Table) List(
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
