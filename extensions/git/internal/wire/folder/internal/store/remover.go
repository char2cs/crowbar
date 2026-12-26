package store

type Remover interface {
	Remove(
		space string,
		key string,
	) error
}
