package provision

type Phase string

const (
	PhaseReady  Phase = "ready"
	PhaseBusy   Phase = "busy"
	PhaseFailed Phase = "failed"
)
