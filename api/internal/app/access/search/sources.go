package search

import (
	"path/filepath"
	"slices"
	"strings"
)

func relevant(
	root string,
	sources []Source,
) (
	kept []Source,
) {
	return slices.DeleteFunc(slices.Clone(sources), func(source Source) bool {
		return !related(root, source.Base)
	})
}

func related(
	root string,
	base string,
) bool {
	return contains(root, base) || contains(base, root)
}

func contains(
	outer string,
	inner string,
) bool {
	cleanOuter := filepath.Clean(outer)
	cleanInner := filepath.Clean(inner)
	return cleanInner == cleanOuter || strings.HasPrefix(cleanInner, cleanOuter+string(filepath.Separator))
}
