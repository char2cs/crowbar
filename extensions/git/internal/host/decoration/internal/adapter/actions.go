package adapter

import (
	"go.bytecodealliance.org/cm"

	action "github.com/char2cs/crowbar/extensions/git/internal/lock/action"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
)

const surfaceActions = "row.actions"

type Actions struct {
	Store surface.Client
}

func (a Actions) Get(folder string) (states []action.State) {
	for _, item := range a.Store.Get(types.TargetFolder(folder), surfaceActions) {
		if wire := item.Actions(); wire != nil {
			states = append(states, decodeStates(wire.Slice())...)
		}
	}
	return states
}

func (a Actions) Set(
	folder string,
	items []action.State,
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
	return a.Store.Set(types.TargetFolder(folder), surfaceActions, []types.Decoration{types.DecorationActions(cm.ToList(encoded))})
}

func decodeStates(states []types.ActionState) (decoded []action.State) {
	decoded = make([]action.State, 0, len(states))
	for _, state := range states {
		decoded = append(decoded, action.State{ID: state.ID, Enabled: state.Enabled})
	}
	return decoded
}
