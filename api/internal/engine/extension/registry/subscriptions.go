package registry

import (
	"context"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func (r *Registry) Subscribing() (
	subscribing []extension.ID,
) {
	for _, entry := range r.catalog.Snapshot().Entries {
		subscribing = append(subscribing, extension.ID(entry.ID))
	}
	return subscribing
}

func (r *Registry) Subscribes(
	_ context.Context,
	id extension.ID,
	name event.Name,
) (
	subscribed bool,
	err error,
) {
	entry, found := r.enabled(id.String())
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
