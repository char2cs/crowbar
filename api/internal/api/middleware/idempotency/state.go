package idempotency

type State int

const (
	Reserved State = iota + 1
	Pending
	Completed
)
