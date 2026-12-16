//go:build tinygo

package importset

import "testing"

func TestConstraintImportsAreBound(t *testing.T) {
	assertBound(t, constraintImports())
}
