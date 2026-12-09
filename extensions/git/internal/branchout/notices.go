package branchout

type Notices interface {
	Set(
		thread string,
		notice Notice,
	) error
	Get(thread string) (
		notice Notice,
		found bool,
		err error,
	)
}
