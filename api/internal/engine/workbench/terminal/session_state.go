package terminal

type sessionState uint8

const (
	stateLive sessionState = iota + 1
	stateSuspended
	stateExited
	stateRemoved
)
