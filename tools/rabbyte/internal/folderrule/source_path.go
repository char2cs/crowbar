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
	return isSource(path) && isTest(path) && !isExternal(path)
}

func IsSource(path string) bool {
	return isSource(path) && !isTest(path) && !isExternal(path)
}

func isSource(path string) bool {
	return slices.Contains(sourceSuffixes(), filepath.Ext(path))
}

func isExternal(path string) bool {
	return slices.ContainsFunc(treerule.External(), func(tree string) bool {
		return strings.Contains("/"+path, "/"+tree+"/")
	})
}

func sourceSuffixes() []string {
	return []string{".go", ".ts", ".tsx", ".rs", ".swift"}
}
