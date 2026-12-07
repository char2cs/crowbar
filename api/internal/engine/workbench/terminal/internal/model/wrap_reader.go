package model

type wrapReader interface {
	RowWrapped(
		y int,
	) bool
	ScrollbackRowWrapped(
		i int,
	) bool
}
