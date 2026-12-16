//go:build tinygo

package imports

import "testing"

func TestLogImportsAreBound(t *testing.T) {
	assertBound(t, logImports())
}
