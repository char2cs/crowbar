//go:build tinygo

package imports

import "testing"

func TestStorageImportsAreBound(t *testing.T) {
	assertBound(t, storageImports())
}
