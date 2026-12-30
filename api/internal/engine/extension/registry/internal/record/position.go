package record

import (
	"cmp"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

const (
	groupBundled = iota
	groupPlaced
	groupReleased
	groupUnreleased
)

type Position struct {
	ID       extension.ID
	Sequence int
	Released bool
	Bundled  bool
}

func (p Position) Compare(
	other Position,
) int {
	return cmp.Or(
		cmp.Compare(p.group(), other.group()),
		cmp.Compare(p.Sequence, other.Sequence),
		cmp.Compare(p.ID, other.ID),
	)
}

func (p Position) group() int {
	if p.Bundled {
		return groupBundled
	}
	if p.Sequence > 0 {
		return groupPlaced
	}
	if p.Released {
		return groupReleased
	}
	return groupUnreleased
}
