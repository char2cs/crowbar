package folder

type FolderState struct {
	Phase  string
	Detail string
}

const (
	PhaseReady  = "ready"
	PhaseBusy   = "busy"
	PhaseFailed = "failed"
)
