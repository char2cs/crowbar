package procenv

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
)

const executableBits = 0o111

func ResolveExecutable(
	name string,
	environ []string,
) string {
	if strings.ContainsRune(name, filepath.Separator) {
		return name
	}
	path, found := LookupEnv(environ, "PATH")
	if !found {
		return binpath.Resolve(name)
	}
	for _, dir := range filepath.SplitList(path) {
		candidate := filepath.Join(dir, name)
		if isExecutableFile(candidate) {
			return candidate
		}
	}
	return binpath.Resolve(name)
}

func isExecutableFile(
	path string,
) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode()&executableBits != 0
}
