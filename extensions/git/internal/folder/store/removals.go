package store

type Removals interface {
	Remove(
		space string,
		key string,
	) error
}
