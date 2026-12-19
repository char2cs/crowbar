package spaceplan

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Folder struct {
	Folder  folder.Folder
	unknown bool
	rehung  bool
}
