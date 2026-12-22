package shell

const (
	Start    = "start"
	Note     = "note"
	End      = "end"
	Stopping = "stopping"
)

const (
	Finished = "finished"
	Failed   = "failed"
	Stopped  = "stopped"
)

const (
	KindShell   = "shell"
	KindMonitor = "monitor"
)

type Shell struct {
	Status, TurnID, Scope string
	Stopping              bool
}

func (s Shell) Live() bool { return s.Status == "" }
