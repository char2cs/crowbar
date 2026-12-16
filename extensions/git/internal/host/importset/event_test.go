//go:build tinygo

package importset

import "testing"

func TestEventImportsAreBound(t *testing.T) {
	assertBound(t, eventImports())
}
