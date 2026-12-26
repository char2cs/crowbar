package source

import (
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gomod"
)

func importPath(dir string) string {
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	for root := absolute; ; root = filepath.Dir(root) {
		if path, found := moduleImportPath(root, absolute); found {
			return path
		}
		if root == filepath.Dir(root) {
			return ""
		}
	}
}

func moduleImportPath(
	root string,
	absolute string,
) (
	path string,
	found bool,
) {
	module, err := gomod.Module(root)
	if err != nil {
		return "", false
	}
	relative, err := filepath.Rel(root, absolute)
	if err != nil {
		return "", false
	}
	return strings.TrimSuffix(module+"/"+filepath.ToSlash(relative), "/."), true
}
