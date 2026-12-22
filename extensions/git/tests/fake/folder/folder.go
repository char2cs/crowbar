package folder

type Folder struct {
	Spec     Spec
	ID       string
	Rev      uint64
	Detached bool
}

const (
	PhaseReady  = "ready"
	PhaseBusy   = "busy"
	PhaseFailed = "failed"
)
