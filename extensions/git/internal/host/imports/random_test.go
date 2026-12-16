//go:build tinygo

package imports

import "testing"

func TestRandomImportsAreBound(t *testing.T) {
	assertBound(t, randomImports())
}
