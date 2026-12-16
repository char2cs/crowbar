//go:build tinygo

package importset

import "testing"

func TestClockImportsAreBound(t *testing.T) {
	assertBound(t, clockImports())
}
