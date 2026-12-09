package folder

type Removals interface {
	Remove(
		space string,
		key string,
	) error
}
