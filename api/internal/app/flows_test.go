package app_test

import "testing"

func TestNew_WiresEveryFlow(t *testing.T) {
	container := newContainer(t)

	assertWired(t, reflectOf(container.Flows.Structure), "Structure")
	assertWired(t, reflectOf(container.Flows.Newthread), "Newthread")
	assertWired(t, reflectOf(container.Flows.Extension), "Extension")
	assertWired(t, reflectOf(container.Flows.Reconcile), "Reconcile")
}
