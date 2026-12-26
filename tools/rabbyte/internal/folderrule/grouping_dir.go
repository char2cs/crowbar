package folderrule

import (
	"os"
	"path/filepath"
	"slices"
)

func allowedGrouping(
	dir string,
	isModule func(dir string) bool,
) bool {
	return slices.Contains(groupingNames(), filepath.Base(dir)) || exemptGrouping(dir) || isModule(dir)
}

func groupingNames() []string {
	return []string{"internal", "src", "crates"}
}

func isModuleRoot(dir string) bool {
	return slices.ContainsFunc(ModuleFiles(), func(name string) bool {
		_, err := os.Stat(filepath.Join(dir, name))
		return err == nil
	})
}

func ModuleFiles() []string {
	return []string{"go.mod", "Cargo.toml", "package.json"}
}
