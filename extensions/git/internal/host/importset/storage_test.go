//go:build tinygo

package importset

import "testing"

func TestStorageImportsAreBound(t *testing.T) {
	assertBound(t, storageImports())
}
