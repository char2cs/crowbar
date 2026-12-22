package port

type Spaces interface {
	Root(space string) (
		root string,
		err error,
	)
}
