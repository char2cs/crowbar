package reconcile

type PathStat interface {
	Exists(
		path string,
	) (
		bool,
		error,
	)
}
