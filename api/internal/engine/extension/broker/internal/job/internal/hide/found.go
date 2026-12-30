package hide

type found int

const (
	absent found = iota
	partial
	present
)
