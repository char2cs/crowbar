package matcher

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
)

func relevant(
	root string,
	sources []ignore.Source,
) (
	kept []ignore.Source,
) {
	return slices.DeleteFunc(slices.Clone(sources), func(source ignore.Source) bool {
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
