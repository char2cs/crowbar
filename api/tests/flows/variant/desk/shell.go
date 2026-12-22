package desk

import (
	"github.com/char2cs/crowbar/api/tests/flows/variant/input"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
)

type Shell struct {
	Keys        input.Keys
	Clicks      input.Clicks
	Drags       input.Drags
	Menus       input.Menus
	Paste       input.Paste
	Panes       observe.Panes
	Clock       observe.Clock
	Restarter   Restarter
	Screenshots observe.Screenshots
	Snapshots   observe.Snapshots
	Supervision Supervision
	Log         string
}
