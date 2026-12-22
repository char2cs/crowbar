package enabled

import (
	"context"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

type contributionBook struct {
	catalog *contribution.Catalog
}

func newBook(
	catalog *contribution.Catalog,
) *contributionBook {
	return &contributionBook{catalog: catalog}
}

func (e *contributionBook) find(
	id string,
) (
	held contribution.Entry,
	found bool,
) {
	for _, entry := range e.catalog.Snapshot().Entries {
		if entry.ID == id {
			return entry, true
		}
	}
	return held, false
}

func (e *contributionBook) RenameAction(
	owner domainextension.ID,
) (
	action string,
	declared bool,
) {
	entry, found := e.find(owner.String())
	action = entry.Contributions.Folders.Rename
	return action, found && action != ""
}

func (e *contributionBook) RetryAction(
	owner domainextension.ID,
) (
	action string,
	declared bool,
) {
	entry, found := e.find(owner.String())
	if !found {
		return "", false
	}
	index := slices.IndexFunc(entry.Contributions.Actions, func(held contribution.Action) bool { return held.Retry })
	if index < 0 {
		return "", false
	}
	return entry.Contributions.Actions[index].ID, true
}

func (e *contributionBook) HeldAction(
	owner domainextension.ID,
	action string,
) bool {
	entry, found := e.find(owner.String())
	if !found {
		return false
	}
	return slices.ContainsFunc(entry.Contributions.Actions, func(held contribution.Action) bool {
		return (held.ID == action && held.Hold) || (held.Opens != nil && held.Opens.OnClose == action)
	})
}

const slotNewThreadFooter = "new-thread.footer"

func (e *contributionBook) DeclaresFooter(
	_ context.Context,
	owner domainextension.ID,
) (
	declared bool,
	err error,
) {
	entry, found := e.find(owner.String())
	return found && declaresSlot(entry, slotNewThreadFooter), nil
}

func declaresSlot(
	entry contribution.Entry,
	slot string,
) bool {
	return slices.Contains(entry.Contributions.Slots, slot)
}

func (e *contributionBook) Footers(
	_ context.Context,
) (
	footers []domainextension.ID,
	err error,
) {
	for _, entry := range e.catalog.Snapshot().Entries {
		if declaresSlot(entry, slotNewThreadFooter) {
			footers = append(footers, domainextension.ID(entry.ID))
		}
	}
	return footers, nil
}

func (e *contributionBook) DeclaresSubmit(
	_ context.Context,
	owner domainextension.ID,
	submit string,
) (
	declared bool,
	err error,
) {
	entry, found := e.find(owner.String())
	return found && declaresHandler(entry, submit), nil
}

func declaresHandler(
	entry contribution.Entry,
	id string,
) bool {
	contributions := entry.Contributions
	return slices.Contains(contributions.Handlers, id) ||
		slices.ContainsFunc(contributions.Actions, func(held contribution.Action) bool { return held.ID == id }) ||
		slices.ContainsFunc(contributions.Commands, func(held contribution.Command) bool { return held.ID == id })
}

func (e *contributionBook) Subscribing() (
	subscribing []domainextension.ID,
) {
	for _, entry := range e.catalog.Snapshot().Entries {
		subscribing = append(subscribing, domainextension.ID(entry.ID))
	}
	return subscribing
}

func (e *contributionBook) Subscribes(
	_ context.Context,
	id domainextension.ID,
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

func (e *contributionBook) WatchIgnore(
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

func New(
	catalog *contribution.Catalog,
) Contributions {
	held := newBook(catalog)
	return Contributions{Actions: held, Footing: held, Subscriptions: held}
}
