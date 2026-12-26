package flowset_test

import "testing"

func TestNew_WiresExtensionFlows(t *testing.T) {
	flows := newFlows(t)

	assertWired(t, reflectOf(flows.Extension), "Extension")
}
