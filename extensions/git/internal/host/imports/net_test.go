//go:build tinygo

package imports

import "testing"

func TestNetImportsAreBound(t *testing.T) {
	assertBound(t, netImports())
}
