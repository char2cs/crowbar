package space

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

func (p Pictures) pathOf(
	id string,
) string {
	return filepath.Join(p.Home, projectsDirName, id, iconFileName)
}
