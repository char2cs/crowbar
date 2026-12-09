package integrate

type Threads interface {
	Running(folder string) (
		running bool,
		err error,
	)
}
