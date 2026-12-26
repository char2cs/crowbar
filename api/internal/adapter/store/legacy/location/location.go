package location

import (
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

func Source(
	h home.Home,
	rel string,
) (
	path string,
) {
	return filepath.Join(h.Root(), filepath.FromSlash(rel))
}

func Target(
	h home.Home,
	file string,
) (
	path string,
) {
	return filepath.Join(h.Store(), file)
}

const ViewFile = "view.db"

func ViewPath(
	h home.Home,
) (
	path string,
) {
	return filepath.Join(h.State(), ViewFile)
}
