package containment

type crashCall int

const (
	callStandard crashCall = iota
	callPulled
	callJob
)
