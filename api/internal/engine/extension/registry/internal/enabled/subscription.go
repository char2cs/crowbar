package enabled

import (
	"context"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func (e *Contributions) Subscribing() (
	subscribing []domain.ExtensionID,
) {
	for _, entry := range e.catalog.Snapshot().Entries {
		subscribing = append(subscribing, domain.ExtensionID(entry.ID))
	}
	return subscribing
}

func (e *Contributions) Subscribes(
	_ context.Context,
	id domain.ExtensionID,
	name event.Name,
) (
	subscribed bool,
	err error,
) {
	entry, found := e.find(id.String())
	if !found {
		return false, nil
	}
	return deliveredUnasked(name) || slices.Contains(entry.Contributions.Events.Subscribe, name.String()), nil
}

func deliveredUnasked(
	name event.Name,
) bool {
	return slices.Contains([]event.Name{
		event.ThreadMoved,
		event.ExtensionActivated,
		event.PermissionGranted,
		event.SettingChanged,
		event.Timer,
	}, name)
}
