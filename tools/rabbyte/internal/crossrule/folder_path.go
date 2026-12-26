package crossrule

import (
	"path/filepath"
	"strings"
)

const parentPrefix = ".." + string(filepath.Separator)

func escapes(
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
