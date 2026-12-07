package terminal

type suspendMode uint8

const (
	suspendIdle suspendMode = iota + 1
	suspendForced
)
