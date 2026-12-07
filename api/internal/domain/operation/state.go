package operation

type State string

const (
	Accepted  State = "accepted"
	Running   State = "running"
	Succeeded State = "succeeded"
	Failed    State = "failed"
	Lapsed    State = "lapsed"
	Cancelled State = "cancelled"
)

func (s State) Open() bool {
	return s == Accepted || s == Running
}

func (s State) Retryable() bool {
	return s == Failed || s == Lapsed
}
