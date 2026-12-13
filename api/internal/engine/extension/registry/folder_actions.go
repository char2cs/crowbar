package registry

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (r *Registry) RenameAction(
	owner domain.ExtensionID,
) (
	action string,
	declared bool,
) {
	entry, found := r.enabled(owner.String())
	action = entry.Contributions.Folders.Rename
	return action, found && action != ""
}

func (r *Registry) IconAction(
	owner domain.ExtensionID,
) (
	action string,
	declared bool,
) {
	entry, found := r.enabled(owner.String())
	action = entry.Contributions.Folders.Icon
	return action, found && action != ""
}

func (r *Registry) RetryAction(
	owner domain.ExtensionID,
) (
	action string,
	declared bool,
) {
	entry, found := r.enabled(owner.String())
	if !found {
		return "", false
	}
	index := slices.IndexFunc(entry.Contributions.Actions, func(held Action) bool { return held.Retry })
	if index < 0 {
		return "", false
	}
	return entry.Contributions.Actions[index].ID, true
}

func (r *Registry) HeldAction(
	owner domain.ExtensionID,
	action string,
) bool {
	entry, found := r.enabled(owner.String())
	if !found {
		return false
	}
	return slices.ContainsFunc(entry.Contributions.Actions, func(held Action) bool {
		return (held.ID == action && held.Hold) || (held.Opens != nil && held.Opens.OnClose == action)
	})
}
