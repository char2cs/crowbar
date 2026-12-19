package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/option"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/surface"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

type Schedule interface {
	Get(target schedule.Target, surface string) (items []schedule.Decoration)
	Clear(target schedule.Target, surface string) error
}

type scheduleStore struct {
	store surface.Client
}

func NewSchedule(imports Imports) Schedule {
	return scheduleStore{store: surface.Client{Imports: imports}}
}

func (s scheduleStore) Get(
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

func (s scheduleStore) Clear(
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
