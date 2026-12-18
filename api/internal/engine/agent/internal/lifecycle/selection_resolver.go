package lifecycle

import (
	"slices"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type SelectionResolver struct {
	catalog SelectionCatalog
	levels  *PermissionLevels
}

func NewSelectionResolver(
	catalog SelectionCatalog,
	levels *PermissionLevels,
) *SelectionResolver {
	return &SelectionResolver{catalog: catalog, levels: levels}
}

func (r *SelectionResolver) Resolve(
	d *spawn.AliasDescriptor,
	selection modelselection.Selection,
) modelselection.Selection {
	selection.PermissionLevel = r.levels.Resolve(r.levels.Available(d), selection.PermissionLevel)
	if selection.Model != "" && !choiceAllowed(d, r.catalog.Models(d), selection.Model) {
		selection.Model = ""
	}
	if selection.Effort != "" && !choiceAllowed(d, r.catalog.Efforts(d, selection.Model), selection.Effort) {
		selection.Effort = ""
	}
	return selection
}

func choiceAllowed(
	d *spawn.AliasDescriptor,
	known []string,
	want string,
) bool {
	if len(known) > 0 {
		return slices.Contains(known, want)
	}
	return d.Model != nil && (d.Model.Discover != nil || d.Model.Manifest != nil)
}
