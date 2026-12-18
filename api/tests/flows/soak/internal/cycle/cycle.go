package cycle

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
)

type Cycle struct {
	Name string
	Run  func(ctx context.Context, flow harness.Flow) error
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
