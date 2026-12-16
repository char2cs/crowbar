//go:build tinygo

package imports

import "testing"

func TestFsImportsAreBound(t *testing.T) {
	assertBound(t, fsImports())
}
