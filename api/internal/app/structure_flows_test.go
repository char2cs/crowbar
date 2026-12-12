package app_test

import "testing"

func TestNew_WiresStructureFlows(t *testing.T) {
	container := newContainer(t)

	assertWired(t, reflectOf(container.Flows.Structure), "Structure")
}
