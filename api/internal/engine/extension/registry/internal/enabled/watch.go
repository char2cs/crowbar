package enabled

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func (e *Contributions) WatchIgnore(
	owner string,
) (
	globs []string,
	subscribed bool,
) {
	entry, found := e.find(owner)
	if !found {
		return nil, false
	}
	events := entry.Contributions.Events
	return slices.Clone(events.WatchIgnore), slices.Contains(events.Subscribe, event.FsChanged.String())
}
