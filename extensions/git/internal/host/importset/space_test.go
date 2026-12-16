//go:build tinygo

package importset

import "testing"

func TestSpaceImportsAreBound(t *testing.T) {
	assertBound(t, spaceImports())
}
