//go:build tinygo

package importset

import "testing"

func TestProcessImportsAreBound(t *testing.T) {
	assertBound(t, processImports())
}
