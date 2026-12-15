package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

type Schedule struct {
	store client
}

func NewSchedule(imports Imports) Schedule {
	return Schedule{store: client{imports: imports}}
}

func (s Schedule) Get(
	target schedule.Target,
	surface string,
) (items []schedule.Decoration) {
	encoded, err := encodeTarget(string(target.Kind), target.ID, target.Path)
	if err != nil {
		return nil
	}
	for _, item := range s.store.get(encoded, surface) {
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
	encoded, err := encodeTarget(string(target.Kind), target.ID, target.Path)
	if err != nil {
		return err
	}
	return s.store.clear(encoded, surface)
}

func decodeChip(chip types.Chip) *schedule.Chip {
	return &schedule.Chip{Icon: chip.Icon.Some(), Action: chip.Action.Some()}
}
