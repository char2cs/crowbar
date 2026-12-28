package crash

type State string

const (
	StateHealthy State = "healthy"
	StateCrashed State = "crashed"
)
