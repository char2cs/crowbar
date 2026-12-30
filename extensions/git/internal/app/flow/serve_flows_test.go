package flow_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
)

func TestNewServeFlowsServesTheHostingInterface(t *testing.T) {
	s := newStack(t)
	flows := flow.NewServeFlows(s.ports, s.core)
	for name, served := range map[string]int{"hosting": len(flows.Hosting.Serves()), "checkouts": len(flows.Checkouts.Serves())} {
		if served == 0 {
			t.Fatalf("%s serves nothing", name)
		}
	}
}
