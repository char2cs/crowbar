package record

type Phase string

const (
	PhaseReady  Phase = "ready"
	PhaseBusy   Phase = "busy"
	PhaseFailed Phase = "failed"
)
