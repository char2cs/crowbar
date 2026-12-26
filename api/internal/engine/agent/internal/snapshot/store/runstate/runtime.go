package runstate

type Runtime struct {
	Phases    Phases
	Waits     Waits
	Runners   Runners
	Terminals Terminals
}
