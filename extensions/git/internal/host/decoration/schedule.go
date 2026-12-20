package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/surface"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

type Schedule interface {
	Get(target schedule.Target, surface string) (items []schedule.Decoration)
	Clear(target schedule.Target, surface string) error
}

func NewSchedule(imports Imports) Schedule {
	return scheduleStore{store: surface.Client{Imports: imports}}
}

func decodeChip(chip types.Chip) *schedule.Chip {
	return &schedule.Chip{Icon: chip.Icon.Some(), Action: chip.Action.Some()}
}
