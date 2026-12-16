//go:build tinygo

package importset

import "testing"

func TestLogImportsAreBound(t *testing.T) {
	assertBound(t, logImports())
}
