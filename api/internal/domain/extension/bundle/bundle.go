package bundle

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Bundle []Entry

func (b Bundle) Holds(
	id extension.ID,
) bool {
	return slices.ContainsFunc(b, func(
		member Entry,
	) bool {
		return member.ID == id
	})
}

func (b Bundle) OnFromStart(
	id extension.ID,
) bool {
	return slices.ContainsFunc(b, func(
		member Entry,
	) bool {
		return member.ID == id && member.OnAtStart
	})
}
