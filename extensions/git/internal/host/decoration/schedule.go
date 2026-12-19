package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/option"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/surface"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

type Schedule struct {
	store surface.Client
}

func NewSchedule(imports Imports) Schedule {
	return Schedule{store: surface.Client{Imports: imports}}
}

func (s Schedule) Get(
	target schedule.Target,
	surface string,
) (items []schedule.Decoration) {
	encoded, err := option.EncodeTarget(string(target.Kind), target.ID, target.Path)
	if err != nil {
		return nil
	}
	for _, item := range s.store.Get(encoded, surface) {
		if chip := item.Chip(); chip != nil {
			items = append(items, schedule.Decoration{Chip: decodeChip(*chip)})
		}
	}
	return items
}

func (s Schedule) Clear(
	target schedule.Target,
	surface string,
) error {
	encoded, err := option.EncodeTarget(string(target.Kind), target.ID, target.Path)
	if err != nil {
		return err
	}
	return s.store.Clear(encoded, surface)
}

func decodeChip(chip types.Chip) *schedule.Chip {
	return &schedule.Chip{Icon: chip.Icon.Some(), Action: chip.Action.Some()}
}
