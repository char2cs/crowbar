package watching

type Watches interface {
	Add(
		entry Watch,
	)
	Remove(
		key string,
	)
}
