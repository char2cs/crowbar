package trust

type Granted bool

func (g Granted) Allows(
	_ string,
) bool {
	return bool(g)
}
