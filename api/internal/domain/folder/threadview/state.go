package threadview

type State string

const (
	Pending State = "pending"
	Ready   State = "ready"
	Running State = "running"
	Failed  State = "failed"
)
