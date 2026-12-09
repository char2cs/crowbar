package fake

import "slices"

type Decorations struct {
	faults *Faults
	stored map[decorationSlot][]Decoration
}

func NewDecorations(faults *Faults) *Decorations {
	return &Decorations{faults: faults, stored: map[decorationSlot][]Decoration{}}
}

func (d *Decorations) Get(
	target Target,
	surface string,
) []Decoration {
	return slices.Clone(d.stored[decorationSlot{target: target, surface: surface}])
}

func (d *Decorations) Set(
	target Target,
	surface string,
	items []Decoration,
) error {
	if err := d.faults.Trip(CallDecorationsSet); err != nil {
		return err
	}
	d.stored[decorationSlot{target: target, surface: surface}] = slices.Clone(items)
	return nil
}

func (d *Decorations) Clear(
	target Target,
	surface string,
) error {
	if err := d.faults.Trip(CallDecorationsClear); err != nil {
		return err
	}
	delete(d.stored, decorationSlot{target: target, surface: surface})
	return nil
}
