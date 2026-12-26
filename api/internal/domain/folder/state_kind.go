package folder

type StateKind string

const (
	StateReady  StateKind = "ready"
	StateBusy   StateKind = "busy"
	StateFailed StateKind = "failed"
)
