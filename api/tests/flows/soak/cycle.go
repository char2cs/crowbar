package soak

import "context"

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
