//go:build tinygo

package imports

import "testing"

func TestClockImportsAreBound(t *testing.T) {
	assertBound(t, clockImports())
}
