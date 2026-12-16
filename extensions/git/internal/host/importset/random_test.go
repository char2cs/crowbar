//go:build tinygo

package importset

import "testing"

func TestRandomImportsAreBound(t *testing.T) {
	assertBound(t, randomImports())
}
