package branchout

type Threads interface {
	Get(id string) (
		thread Thread,
		err error,
	)
	Move(
		thread string,
		folder string,
		prepare string,
		values string,
	) error
}
