package prompt

type Attached interface {
	Attached(
		runnerID string,
	) bool
}
