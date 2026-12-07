package command

import (
	"cmp"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func arrange(
	spaces []space.Space,
	id string,
	target int,
) []space.Space {
	arranged := slices.Clone(spaces)
	slices.SortFunc(
		arranged,
		func(
			a space.Space,
			b space.Space,
		) int {
			return cmp.Or(cmp.Compare(a.Order, b.Order), strings.Compare(a.ID, b.ID))
		},
	)
	at := slices.IndexFunc(arranged, func(s space.Space) bool { return s.ID == id })
	moved := arranged[at]
	arranged = slices.Delete(arranged, at, at+1)
	arranged = slices.Insert(arranged, min(max(target, 0), len(arranged)), moved)
	for i := range arranged {
		arranged[i].Order = i
	}
	return arranged
}

func changedAmong(
	before []space.Space,
	after []space.Space,
) []space.Space {
	return slices.DeleteFunc(slices.Clone(after), func(s space.Space) bool {
		return slices.Contains(before, s)
	})
}
