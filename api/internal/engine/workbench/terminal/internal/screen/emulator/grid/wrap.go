package grid

type Wrap interface {
	RowWrapped(
		y int,
	) bool
	ScrollbackRowWrapped(
		i int,
	) bool
}
