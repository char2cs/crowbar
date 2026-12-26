package entry

type State uint8

const (
	Live State = iota + 1
	Suspended
	Exited
	Removed
)
