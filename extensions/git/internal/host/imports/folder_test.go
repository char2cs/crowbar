//go:build tinygo

package imports

import "testing"

func TestFolderImportsAreBound(t *testing.T) {
	assertBound(t, folderImports())
}
