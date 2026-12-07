package variant

type Status int

const (
	StatusPassed Status = iota
	StatusSkipped
	StatusFailed
)
