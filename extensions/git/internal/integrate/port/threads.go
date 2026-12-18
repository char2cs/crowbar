package port

type Threads interface {
	Running(folder string) (
		running bool,
		err error,
	)
}
