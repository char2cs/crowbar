package port

type DeliverPaths interface {
	Exists(
		path string,
	) (
		bool,
		error,
	)
}
