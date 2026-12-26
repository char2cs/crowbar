package record

const (
	StatePending = "pending"
	StateReady   = "ready"
	StateRunning = "running"
	StateFailed  = "failed"
)

func StateOf(
	record Record,
) string {
	if record.State == "" {
		return StateReady
	}
	return record.State
}
