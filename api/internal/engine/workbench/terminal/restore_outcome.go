package terminal

type restoreOutcome uint8

const (
	outcomeRestored restoreOutcome = iota + 1
	outcomeDropped
	outcomeEvicted
)
