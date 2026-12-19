package decoration

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
)

type decorationSlot struct {
	target  view.Target
	surface string
}

type Decorations struct {
	faults *fault.Faults
	stored map[decorationSlot][]Decoration
}

func NewDecorations(faults *fault.Faults) *Decorations {
	return &Decorations{faults: faults, stored: map[decorationSlot][]Decoration{}}
}

func (d *Decorations) Get(
	target view.Target,
	surface string,
) []Decoration {
	return slices.Clone(d.stored[decorationSlot{target: target, surface: surface}])
}

func (d *Decorations) Set(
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

func (d *Decorations) Clear(
	target view.Target,
	surface string,
) error {
	if err := d.faults.Trip(fault.CallDecorationsClear); err != nil {
		return err
	}
	delete(d.stored, decorationSlot{target: target, surface: surface})
	return nil
}
