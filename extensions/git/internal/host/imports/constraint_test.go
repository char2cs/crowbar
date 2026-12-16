//go:build tinygo

package imports

import "testing"

func TestConstraintImportsAreBound(t *testing.T) {
	assertBound(t, constraintImports())
}
