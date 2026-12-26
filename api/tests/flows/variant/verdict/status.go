package verdict

type Status int

const (
	StatusPassed Status = iota
	StatusSkipped
	StatusFailed
)
