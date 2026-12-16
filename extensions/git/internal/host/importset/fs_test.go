//go:build tinygo

package importset

import "testing"

func TestFsImportsAreBound(t *testing.T) {
	assertBound(t, fsImports())
}
