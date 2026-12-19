package surface

type Attached interface {
	Attached(
		runnerID string,
	) bool
}
