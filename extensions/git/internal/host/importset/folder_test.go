//go:build tinygo

package importset

import "testing"

func TestFolderImportsAreBound(t *testing.T) {
	assertBound(t, folderImports())
}
