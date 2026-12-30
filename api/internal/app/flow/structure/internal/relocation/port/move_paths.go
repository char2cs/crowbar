package port

type MovePaths interface {
	Exists(
		path string,
	) (
		bool,
		error,
	)
}
