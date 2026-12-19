package migrate

import (
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Imported struct {
	Folder     domainfolder.Folder
	Allocation string
	Image      []byte
}
