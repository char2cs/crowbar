package collection

type Status string

const (
	StatusReady    Status = "ready"
	StatusPending  Status = "pending"
	StatusTimedOut Status = "timed-out"
	StatusFailed   Status = "failed"
)
