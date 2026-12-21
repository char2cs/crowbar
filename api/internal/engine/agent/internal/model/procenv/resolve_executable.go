package procenv

import (
	"os"
	"path/filepath"
	"strings"
)

const executableBits = 0o111

func ResolveExecutable(
	name string,
	environ []string,
	fallback func(string) string,
) string {
	if strings.ContainsRune(name, filepath.Separator) {
		return name
	}
	path, found := LookupEnv(environ, "PATH")
	if !found {
		return fallback(name)
	}
	for _, dir := range filepath.SplitList(path) {
		candidate := filepath.Join(dir, name)
		if isExecutableFile(candidate) {
			return candidate
		}
	}
	return fallback(name)
}

func isExecutableFile(
	path string,
) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode()&executableBits != 0
}
