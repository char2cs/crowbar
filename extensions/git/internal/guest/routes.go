package guest

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
)

type Routes struct {
	Actions    map[string]route.ActionFunc
	Tools      map[string]route.ToolFunc
	Events     map[string]route.EventFunc
	Slots      map[string]route.SlotFunc
	Serves     map[slot.ServeKey]route.ServeFunc
	Migrations map[uint32]route.MigrateFunc
}
