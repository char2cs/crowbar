package migration

import "github.com/char2cs/crowbar/api/internal/domain/folder"

type FolderWrite struct {
	Folder     folder.Folder
	Allocation string
	Image      []byte
}
