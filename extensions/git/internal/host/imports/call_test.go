//go:build tinygo

package imports

import "testing"

func TestCallImportsAreBound(t *testing.T) {
	assertBound(t, callImports())
}
