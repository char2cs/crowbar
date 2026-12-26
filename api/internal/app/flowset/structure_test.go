package flowset_test

import "testing"

func TestNew_WiresStructureFlows(t *testing.T) {
	flows := newFlows(t)

	assertWired(t, reflectOf(flows.Structure), "Structure")
}
