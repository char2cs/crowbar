package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/surface"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

const surfaceActions = "row.actions"

type Actions interface {
	Get(folder string) (states []lock.State)
	Set(folder string, items []lock.State) error
}

func NewActions(imports Imports) Actions {
	return importedActions{store: surface.Client{Imports: imports}}
}

func decodeStates(states []types.ActionState) (decoded []lock.State) {
	decoded = make([]lock.State, 0, len(states))
	for _, state := range states {
		decoded = append(decoded, lock.State{ID: state.ID, Enabled: state.Enabled})
	}
	return decoded
}
