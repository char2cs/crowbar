package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
)

type decorationSlot struct {
	target  view.Target
	surface string
}

func NewDecorations(faults *fault.Fake) *Fake {
	return &Fake{faults: faults, stored: map[decorationSlot][]Decoration{}}
}
