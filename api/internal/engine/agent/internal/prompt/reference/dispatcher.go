package reference

type Dispatcher interface {
	Dispatch(
		threadID string,
		text string,
	) (
		string,
		error,
	)
}
