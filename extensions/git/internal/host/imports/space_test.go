//go:build tinygo

package imports

import "testing"

func TestSpaceImportsAreBound(t *testing.T) {
	assertBound(t, spaceImports())
}
