package decorate

type Marked interface {
	Badged(folder string) (
		paths []string,
		err error,
	)
	Record(
		folder string,
		paths []string,
	) error
}
