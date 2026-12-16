package soak

import "context"

type Targets struct {
	Space     string
	RepoSpace string
	GitFolder string
}

type Flow struct {
	Caller    Caller
	Clock     Clock
	Targets   Targets
	Reconnect func(ctx context.Context) error
}

type Cycle struct {
	Name string
	Run  func(ctx context.Context, flow Flow) error
}

func Cycles() []Cycle {
	return []Cycle{
		{Name: "thread", Run: threadCycle},
		{Name: "terminal", Run: terminalCycle},
		{Name: "tree", Run: treeCycle},
		{Name: "git", Run: gitCycle},
		{Name: "reconnect", Run: reconnectCycle},
	}
}
