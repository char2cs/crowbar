package migrate

type Threads interface {
	Get(id string) (
		thread Thread,
		found bool,
		err error,
	)
	Move(
		thread string,
		folder string,
		prepare string,
		values string,
	) error
}
