package folderpath

import (
	"path/filepath"
	"strings"
)

const parentPrefix = ".." + string(filepath.Separator)

func Escapes(
	folder string,
	base string,
	reference string,
) bool {
	resolved := filepath.Join(base, reference)
	if filepath.IsAbs(reference) {
		resolved = filepath.Clean(reference)
	}
	relative, err := filepath.Rel(folder, resolved)
	return err != nil || relative == ".." || strings.HasPrefix(relative, parentPrefix)
}
