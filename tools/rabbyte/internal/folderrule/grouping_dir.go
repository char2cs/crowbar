package folderrule

import (
	"os"
	"path/filepath"
	"slices"
)

func allowedGrouping(dir string) bool {
	return slices.Contains(groupingNames(), filepath.Base(dir)) || isModuleRoot(dir)
}

func groupingNames() []string {
	return []string{"internal", "src", "crates"}
}

func isModuleRoot(dir string) bool {
	return slices.ContainsFunc(moduleFiles(), func(name string) bool {
		_, err := os.Stat(filepath.Join(dir, name))
		return err == nil
	})
}

func moduleFiles() []string {
	return []string{"go.mod", "Cargo.toml", "package.json"}
}
