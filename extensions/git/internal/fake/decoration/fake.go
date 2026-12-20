package decoration

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
)

type Fake struct {
	faults *fault.Fake
	stored map[decorationSlot][]Decoration
}

func (d *Fake) Get(
	target view.Target,
	surface string,
) []Decoration {
	return slices.Clone(d.stored[decorationSlot{target: target, surface: surface}])
}

func (d *Fake) Set(
	target view.Target,
	surface string,
	items []Decoration,
) error {
	if err := d.faults.Trip(fault.CallDecorationsSet); err != nil {
		return err
	}
	d.stored[decorationSlot{target: target, surface: surface}] = slices.Clone(items)
	return nil
}

func (d *Fake) Clear(
	target view.Target,
	surface string,
) error {
	if err := d.faults.Trip(fault.CallDecorationsClear); err != nil {
		return err
	}
	delete(d.stored, decorationSlot{target: target, surface: surface})
	return nil
}
