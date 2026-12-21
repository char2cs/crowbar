package folderrule

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule"
)

func relativeTo(
	root string,
	path string,
) string {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(relative)
}

func isCountedTest(path string) bool {
	return isSource(path) && isTest(path) && !isVendored(path)
}

func IsSource(path string) bool {
	return isSource(path) && !isTest(path) && !isVendored(path)
}

func isSource(path string) bool {
	return slices.Contains(sourceSuffixes(), filepath.Ext(path))
}

func isVendored(path string) bool {
	return slices.ContainsFunc(treerule.Vendored(), func(vendored string) bool {
		return strings.Contains("/"+path, "/"+vendored+"/")
	})
}

func sourceSuffixes() []string {
	return []string{".go", ".ts", ".tsx", ".rs", ".swift"}
}
