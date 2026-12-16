//go:build tinygo

package imports

import "testing"

func TestDecorationImportsAreBound(t *testing.T) {
	assertBound(t, decorationImports())
}
