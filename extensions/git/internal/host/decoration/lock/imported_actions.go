package lock

import (
	"maps"
	"slices"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	"github.com/char2cs/crowbar/extensions/git/internal/rowaction"
)

const surfaceActions = "row.actions"

type importedActions struct {
	store surface.Client
}

func NewActions(imports surface.Imports) Actions {
	return importedActions{store: surface.New(imports)}
}

func (a importedActions) Set(
	folder string,
	items []rowaction.State,
) error {
	encoded := make([]types.ActionState, 0, len(items))
	for _, item := range items {
		encoded = append(encoded, types.ActionState{
			ID:      item.ID,
			Enabled: item.Enabled,
			Checked: cm.None[bool](),
			Label:   cm.None[string](),
			Tooltip: cm.None[string](),
			Params:  cm.ToList(encodeParams(item.Params)),
		})
	}
	return a.store.Set(types.TargetFolder(folder), surfaceActions, []types.Decoration{types.DecorationActions(cm.ToList(encoded))})
}

func encodeParams(params map[string]string) (pairs [][2]string) {
	for _, name := range slices.Sorted(maps.Keys(params)) {
		pairs = append(pairs, [2]string{name, params[name]})
	}
	return pairs
}
