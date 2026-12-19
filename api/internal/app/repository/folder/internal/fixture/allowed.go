package fixture

type Allowed map[string]bool

func (a Allowed) Allows(
	path string,
) bool {
	return a[path]
}
