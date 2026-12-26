package lifecycle

type Mode uint8

const (
	Idle Mode = iota + 1
	Forced
)
