package app_test

import "testing"

func TestNew_WiresExtensionFlows(t *testing.T) {
	container := newContainer(t)

	assertWired(t, reflectOf(container.Flows.Extension), "Extension")
}
