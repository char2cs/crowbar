package file

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
)

func Canonical(path string) string {
	return safepath.Canonical(path)
}

func Locate(
	path string,
	roots []string,
) (
	hits []int,
	rel string,
) {
	return safepath.Locate(path, roots)
}
