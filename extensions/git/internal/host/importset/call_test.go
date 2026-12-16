//go:build tinygo

package importset

import "testing"

func TestCallImportsAreBound(t *testing.T) {
	assertBound(t, callImports())
}
