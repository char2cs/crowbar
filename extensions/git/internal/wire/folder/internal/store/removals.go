package store

type removals struct {
	remover Remover
}

func NewRemovals(remover Remover) removals {
	return removals{remover: remover}
}

func (r removals) Remove(
	space string,
	key string,
) error {
	return r.remover.Remove(space, key)
}
