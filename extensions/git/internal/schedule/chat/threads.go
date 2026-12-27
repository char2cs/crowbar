package chat

type Threads interface {
	Get(id string) (
		thread Thread,
		err error,
	)
}
