package folderrule

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule"
)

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
