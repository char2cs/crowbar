package model

const (
	PlanStepPending = "pending"
	PlanStepActive  = "active"
	PlanStepDone    = "done"
	PlanStepRemoved = "removed"
)

type PlanStep struct {
	Text   string
	Status string
}
