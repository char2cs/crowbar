package enabled

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func (e *Contributions) RenameAction(
	owner domain.ExtensionID,
) (
	action string,
	declared bool,
) {
	entry, found := e.find(owner.String())
	action = entry.Contributions.Folders.Rename
	return action, found && action != ""
}

func (e *Contributions) IconAction(
	owner domain.ExtensionID,
) (
	action string,
	declared bool,
) {
	entry, found := e.find(owner.String())
	action = entry.Contributions.Folders.Icon
	return action, found && action != ""
}

func (e *Contributions) RetryAction(
	owner domain.ExtensionID,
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

func (e *Contributions) HeldAction(
	owner domain.ExtensionID,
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
