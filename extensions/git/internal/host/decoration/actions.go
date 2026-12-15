package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"go.bytecodealliance.org/cm"
)

const surfaceActions = "row.actions"

type Actions struct {
	store client
}

func NewActions(imports Imports) Actions {
	return Actions{store: client{imports: imports}}
}

func (a Actions) Get(folder string) (states []lock.ActionState) {
	for _, item := range a.store.get(types.TargetFolder(folder), surfaceActions) {
		if actions := item.Actions(); actions != nil {
			states = append(states, decodeStates(actions.Slice())...)
		}
	}
	return states
}

func (a Actions) Set(
	folder string,
	items []lock.ActionState,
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
	return a.store.set(types.TargetFolder(folder), surfaceActions, []types.Decoration{types.DecorationActions(cm.ToList(encoded))})
}

func decodeStates(states []types.ActionState) (decoded []lock.ActionState) {
	decoded = make([]lock.ActionState, 0, len(states))
	for _, state := range states {
		decoded = append(decoded, lock.ActionState{ID: state.ID, Enabled: state.Enabled})
	}
	return decoded
}
