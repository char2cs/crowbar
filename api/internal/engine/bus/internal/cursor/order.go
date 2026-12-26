package cursor

import "cmp"

type Order int

const (
	Equal      Order = 0
	Before     Order = 1
	After      Order = 2
	Concurrent Order = Before | After
)

func (c Cursor) Compare(
	other Cursor,
) (
	order Order,
) {
	for source := range sources(c, other) {
		order |= directionOf(cmp.Compare(c[source], other[source]))
	}
	return order
}

func directionOf(
	sign int,
) (
	order Order,
) {
	switch {
	case sign > 0:
		return After
	case sign < 0:
		return Before
	}
	return Equal
}
