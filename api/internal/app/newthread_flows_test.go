package app_test

import "testing"

func TestNew_WiresNewthreadFlows(t *testing.T) {
	container := newContainer(t)

	assertWired(t, reflectOf(container.Flows.Newthread), "Newthread")
}
