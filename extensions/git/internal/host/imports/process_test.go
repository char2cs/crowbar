//go:build tinygo

package imports

import "testing"

func TestProcessImportsAreBound(t *testing.T) {
	assertBound(t, processImports())
}
