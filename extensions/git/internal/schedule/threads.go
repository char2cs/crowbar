package schedule

type Threads interface {
	List(folder string) (
		ids []string,
		err error,
	)
	Get(id string) (
		thread Thread,
		err error,
	)
}
