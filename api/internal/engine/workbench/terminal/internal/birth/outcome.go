package birth

type outcome uint8

const (
	outcomeRestored outcome = iota + 1
	outcomeDropped
	outcomeEvicted
)
