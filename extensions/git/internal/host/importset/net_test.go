//go:build tinygo

package importset

import "testing"

func TestNetImportsAreBound(t *testing.T) {
	assertBound(t, netImports())
}
