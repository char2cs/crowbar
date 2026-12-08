package pool

type Lane int

const (
	Slot Lane = iota
	User
	Background
)

const laneCount = int(Background) + 1
