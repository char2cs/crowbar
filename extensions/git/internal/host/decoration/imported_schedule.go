package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/option"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	badge "github.com/char2cs/crowbar/extensions/git/internal/schedule/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	row "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

type importedSchedule struct {
	store surface.Client
}

func NewSchedule(imports surface.Imports) Schedule {
	return importedSchedule{store: surface.New(imports)}
}

func (s importedSchedule) Get(
	target row.Target,
	surface string,
) (items []badge.Decoration) {
	encoded, err := option.EncodeTarget(string(target.Kind), target.ID, target.Path)
	if err != nil {
		return nil
	}
	for _, item := range s.store.Get(encoded, surface) {
		if chip := item.Chip(); chip != nil {
			items = append(items, badge.Decoration{Chip: decodeChip(*chip)})
		}
	}
	return items
}

func (s importedSchedule) Clear(
	target row.Target,
	surface string,
) error {
	encoded, err := option.EncodeTarget(string(target.Kind), target.ID, target.Path)
	if err != nil {
		return err
	}
	return s.store.Clear(encoded, surface)
}

func decodeChip(chip types.Chip) *pr.Chip {
	return &pr.Chip{Icon: chip.Icon.Some(), Action: chip.Action.Some()}
}
