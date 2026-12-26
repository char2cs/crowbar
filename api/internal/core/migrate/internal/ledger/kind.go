package ledger

const (
	recordVersion = 1

	KindRunStart   = "run.start"
	KindBackup     = "backup"
	KindStepStart  = "step.start"
	KindCheckpoint = "checkpoint"
	KindNote       = "note"
	KindStepDone   = "step.done"
	KindStepFail   = "step.fail"
	KindRunEnd     = "run.end"

	OutcomeApplied     = "applied"
	OutcomeCompleted   = "completed"
	OutcomeFailed      = "failed"
	OutcomeInterrupted = "interrupted"
)
