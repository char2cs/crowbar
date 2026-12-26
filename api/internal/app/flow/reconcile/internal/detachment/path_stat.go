package detachment

type PathStat interface {
	Exists(
		path string,
	) (
		bool,
		error,
	)
}
