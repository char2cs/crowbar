package enabled

import (
	"context"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func (e *Contributions) DeclaresSubmit(
	_ context.Context,
	extension domain.ExtensionID,
	submit string,
) (
	declared bool,
	err error,
) {
	entry, found := e.find(extension.String())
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
