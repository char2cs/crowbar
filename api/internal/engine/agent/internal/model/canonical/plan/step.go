package plan

const (
	StepPending = "pending"
	StepActive  = "active"
	StepDone    = "done"
	StepRemoved = "removed"
)

type Step struct {
	Text   string
	Status string
}
