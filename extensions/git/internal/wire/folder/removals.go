package folder

type Removals struct {
	remover Remover
}

func NewRemovals(remover Remover) Removals {
	return Removals{remover: remover}
}

func (r Removals) Remove(
	space string,
	key string,
) error {
	return r.remover.Remove(space, key)
}
