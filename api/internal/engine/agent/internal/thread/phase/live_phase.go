package phase

type Phase string

const (
	PhaseDormant   Phase = "dormant"
	PhaseStarting  Phase = "starting"
	PhaseLive      Phase = "live"
	PhaseSwitching Phase = "switching"
	PhaseStopping  Phase = "stopping"
)
