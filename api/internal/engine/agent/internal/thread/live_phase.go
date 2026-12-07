package thread

type LivePhase string

const (
	PhaseDormant   LivePhase = "dormant"
	PhaseStarting  LivePhase = "starting"
	PhaseLive      LivePhase = "live"
	PhaseSwitching LivePhase = "switching"
	PhaseStopping  LivePhase = "stopping"
)
