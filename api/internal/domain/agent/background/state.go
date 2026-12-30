package background

type State string

const (
	StateWorking State = "working"
	StateWaiting State = "waiting"
	StateQuiet   State = "quiet"
)
