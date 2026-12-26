package notice

type Store interface {
	Set(
		thread string,
		notice Notice,
	) error
	Get(thread string) (
		notice Notice,
		found bool,
		err error,
	)
	Replay(space string) error
}
