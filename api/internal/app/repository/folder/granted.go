package folder

type granted bool

func (g granted) Allows(
	_ string,
) bool {
	return bool(g)
}
