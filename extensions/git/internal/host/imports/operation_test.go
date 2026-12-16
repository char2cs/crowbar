//go:build tinygo

package imports

import "testing"

func TestOperationImportsAreBound(t *testing.T) {
	assertBound(t, operationImports())
}
