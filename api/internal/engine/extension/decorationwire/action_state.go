package decorationwire

import (
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type ActionState struct {
	ID      string      `json:"id"`
	Enabled bool        `json:"enabled"`
	Checked *bool       `json:"checked,omitempty"`
	Label   *string     `json:"label,omitempty"`
	Tooltip *string     `json:"tooltip,omitempty"`
	Params  [][2]string `json:"params"`
}

func FromActionStates(
	states []wittypes.ActionState,
) (
	wired []ActionState,
) {
	wired = make([]ActionState, 0, len(states))
	for _, state := range states {
		wired = append(wired, ActionState{
			ID:      state.Id,
			Enabled: state.Enabled,
			Checked: state.Checked,
			Label:   state.Label,
			Tooltip: state.Tooltip,
			Params:  pairsOf(state.Params),
		})
	}
	return wired
}

func WitActionStates(
	wired []ActionState,
) (
	states []wittypes.ActionState,
) {
	states = make([]wittypes.ActionState, 0, len(wired))
	for _, one := range wired {
		states = append(states, wittypes.ActionState{
			Id:      one.ID,
			Enabled: one.Enabled,
			Checked: one.Checked,
			Label:   one.Label,
			Tooltip: one.Tooltip,
			Params:  witPairs(one.Params),
		})
	}
	return states
}

func pairsOf(
	params []witabi.Tuple2[string, string],
) (
	pairs [][2]string,
) {
	pairs = make([][2]string, 0, len(params))
	for _, param := range params {
		pairs = append(pairs, [2]string{param.F0, param.F1})
	}
	return pairs
}

func witPairs(
	pairs [][2]string,
) (
	params []witabi.Tuple2[string, string],
) {
	params = make([]witabi.Tuple2[string, string], 0, len(pairs))
	for _, pair := range pairs {
		params = append(params, witabi.Tuple2[string, string]{F0: pair[0], F1: pair[1]})
	}
	return params
}
