package flowset_test

import "testing"

func TestNew_WiresNewthreadFlows(t *testing.T) {
	flows := newFlows(t)

	assertWired(t, reflectOf(flows.Newthread), "Newthread")
}
