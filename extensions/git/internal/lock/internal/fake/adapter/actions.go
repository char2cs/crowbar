package adapter

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/action"
)

const ActionsSurface = "row.actions"

type actions struct {
	decorations *decoration.Decorations
}

func NewActions(host *decoration.Decorations) action.Actions {
	return actions{decorations: host}
}

func (a actions) Get(folder string) (states []action.State) {
	for _, shown := range a.decorations.Get(FolderTarget(folder), ActionsSurface) {
		for _, actionValue := range shown.Actions {
			states = append(states, action.State{ID: actionValue.ID, Enabled: actionValue.Enabled})
		}
	}
	return states
}

func (a actions) Set(
	folder string,
	items []action.State,
) error {
	var states []decoration.ActionState
	for _, item := range items {
		states = append(states, decoration.ActionState{ID: item.ID, Enabled: item.Enabled})
	}
	return a.decorations.Set(FolderTarget(folder), ActionsSurface, []decoration.Decoration{{Actions: states}})
}
