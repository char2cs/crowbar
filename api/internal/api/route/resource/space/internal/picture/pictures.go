package picture

import "path/filepath"

const (
	projectsDirName = "projects"
	iconFileName    = "icon"
)

type Pictures struct {
	Files   Files
	Uploads Uploads
	Emojis  Emojis
	Home    string
}

func (p Pictures) PathOf(
	id string,
) string {
	return filepath.Join(p.Home, projectsDirName, id, iconFileName)
}
