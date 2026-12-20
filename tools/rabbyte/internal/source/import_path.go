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
		module, err := gomod.Module(root)
		if err == nil {
			relative, _ := filepath.Rel(root, absolute)
			return strings.TrimSuffix(module+"/"+filepath.ToSlash(relative), "/.")
		}
		if root == filepath.Dir(root) {
			return ""
		}
	}
}
