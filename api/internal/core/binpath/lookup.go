package binpath

type Lookup func(name string) string

func NewLookup() Lookup {
	return Resolve
}

func (l Lookup) Resolve(
	name string,
) string {
	return l(name)
}
