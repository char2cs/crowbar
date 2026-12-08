package pool

type Overflow int

const (
	Queue Overflow = iota
	Refuse
)
