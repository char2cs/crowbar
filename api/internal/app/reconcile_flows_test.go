package app_test

import "testing"

func TestNew_WiresReconcileFlows(t *testing.T) {
	container := newContainer(t)

	assertWired(t, reflectOf(container.Flows.Reconcile), "Reconcile")
}
