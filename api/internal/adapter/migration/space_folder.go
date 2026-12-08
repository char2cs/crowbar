package migration

import "github.com/char2cs/crowbar/api/internal/domain/folder"

type spaceFolder struct {
	folder  folder.Folder
	unknown bool
	rehung  bool
}
