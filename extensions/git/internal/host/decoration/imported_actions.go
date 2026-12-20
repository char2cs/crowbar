package decoration

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/surface"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type importedActions struct {
	store surface.Client
}

func (a importedActions) Get(folder string) (states []lock.State) {
	for _, item := range a.store.Get(types.TargetFolder(folder), surfaceActions) {
		if wire := item.Actions(); wire != nil {
			states = append(states, decodeStates(wire.Slice())...)
		}
	}
	return states
}

func (a importedActions) Set(
	folder string,
	items []lock.State,
) error {
	encoded := make([]types.ActionState, 0, len(items))
	for _, item := range items {
		encoded = append(encoded, types.ActionState{
			ID:      item.ID,
			Enabled: item.Enabled,
			Checked: cm.None[bool](),
			Label:   cm.None[string](),
			Tooltip: cm.None[string](),
		})
	}
	return a.store.Set(types.TargetFolder(folder), surfaceActions, []types.Decoration{types.DecorationActions(cm.ToList(encoded))})
}
