package flowset_test

import "testing"

func TestNew_WiresReconcileFlows(t *testing.T) {
	flows := newFlows(t)

	assertWired(t, reflectOf(flows.Reconcile), "Reconcile")
}
