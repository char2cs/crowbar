package seat

type Lane int

const (
	Slot Lane = iota
	User
	Background
)

const Count = int(Background) + 1
