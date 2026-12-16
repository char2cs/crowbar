//go:build tinygo

package importset

import "testing"

func TestOperationImportsAreBound(t *testing.T) {
	assertBound(t, operationImports())
}
