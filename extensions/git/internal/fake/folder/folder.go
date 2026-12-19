package folder

type Folder struct {
	Spec     FolderSpec
	ID       string
	Rev      uint64
	Detached bool
}

type FolderState struct {
	Phase  string
	Detail string
}

const (
	PhaseReady  = "ready"
	PhaseBusy   = "busy"
	PhaseFailed = "failed"
)
