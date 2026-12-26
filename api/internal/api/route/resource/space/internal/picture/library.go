package picture

import "path/filepath"

const (
	projectsDirName = "projects"
	iconFileName    = "icon"
)

type Library struct {
	Files   Files
	Uploads Uploads
	Emojis  Emojis
	Home    string
}

func (p Library) PathOf(
	id string,
) string {
	return filepath.Join(p.Home, projectsDirName, id, iconFileName)
}
