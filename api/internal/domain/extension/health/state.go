package health

type State string

const (
	StateHealthy State = "healthy"
	StateBackoff State = "backoff"
	StateCrashed State = "crashed"
)
