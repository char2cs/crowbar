package note

type Remover interface {
	ForceRemove(
		repo string,
		path string,
	) error
}
