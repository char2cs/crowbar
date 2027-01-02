package port

type Changes interface {
	Count(dir string) (
		files int,
		err error,
	)
}
