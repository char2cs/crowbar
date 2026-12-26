package kind

type Func int

const (
	Free Func = iota
	Method
	Static
	Constructor
)
