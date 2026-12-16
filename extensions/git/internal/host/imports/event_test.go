//go:build tinygo

package imports

import "testing"

func TestEventImportsAreBound(t *testing.T) {
	assertBound(t, eventImports())
}
