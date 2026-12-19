package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
)

const surfaceActions = "row.actions"

type Actions struct {
	store surface.Client
}

func NewActions(imports surface.Imports) Actions {
	return Actions{store: surface.Client{Imports: imports}}
}

func (a Actions) Get(folder string) (states []lock.State) {
	for _, item := range a.store.Get(types.TargetFolder(folder), surfaceActions) {
		if actions := item.Actions(); actions != nil {
			states = append(states, decodeStates(actions.Slice())...)
		}
	}
	return states
}

func (a Actions) Set(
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

func decodeStates(states []types.ActionState) (decoded []lock.State) {
	decoded = make([]lock.State, 0, len(states))
	for _, state := range states {
		decoded = append(decoded, lock.State{ID: state.ID, Enabled: state.Enabled})
	}
	return decoded
}
