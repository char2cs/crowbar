//go:build tinygo

package importset

import "testing"

func TestThreadImportsAreBound(t *testing.T) {
	assertBound(t, threadImports())
}
