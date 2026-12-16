//go:build tinygo

package imports

import "testing"

func TestThreadImportsAreBound(t *testing.T) {
	assertBound(t, threadImports())
}
