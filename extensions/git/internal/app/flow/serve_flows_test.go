package flow_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
)

func TestNewServeFlowsServesTheHostingInterface(t *testing.T) {
	s := newStack(t)
	serves := flow.NewServeFlows(s.ports, s.core).Hosting.Serves()
	if len(serves) == 0 {
		t.Fatal("hosting serves nothing")
	}
}
