package registry

type Lookup[C Conn] interface {
	Set(
		runnerID string,
		conn C,
	)
	Get(
		runnerID string,
	) (
		conn C,
		ok bool,
	)
	Drop(
		runnerID string,
	)
}
