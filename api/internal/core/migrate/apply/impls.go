package apply

type Impls map[int]Impl

func (i Impls) Implements(
	number int,
) bool {
	return i[number].Apply != nil
}
