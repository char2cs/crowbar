//go:build tinygo

package importset

import "testing"

func TestDecorationImportsAreBound(t *testing.T) {
	assertBound(t, decorationImports())
}
