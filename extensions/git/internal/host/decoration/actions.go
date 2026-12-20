package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/adapter"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	action "github.com/char2cs/crowbar/extensions/git/internal/lock/action"
)

type Actions interface {
	Get(folder string) (states []action.State)
	Set(folder string, items []action.State) error
}

func NewActions(imports surface.Imports) Actions {
	return adapter.Actions{Store: surface.Client{Imports: imports}}
}
