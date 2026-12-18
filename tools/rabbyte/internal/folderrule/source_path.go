package folderrule

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treespec"
)

func sourceIn(root string) func(path string) bool {
	return func(path string) bool {
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return false
		}
		slashed := filepath.ToSlash(relative)
		return isSource(slashed) && !isTest(slashed) && !isVendored(slashed)
	}
}

func isSource(path string) bool {
	return slices.Contains(sourceSuffixes(), filepath.Ext(path))
}

func isVendored(path string) bool {
	return slices.ContainsFunc(treespec.Vendored(), func(vendored string) bool {
		return strings.Contains("/"+path, "/"+vendored+"/")
	})
}

func sourceSuffixes() []string {
	return []string{".go", ".ts", ".tsx", ".rs", ".swift"}
}
