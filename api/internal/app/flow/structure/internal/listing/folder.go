package listing

import (
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Folder struct {
	domainfolder.Folder
	OwnerEnabled bool
	FileWrite    FileWrite
	Working      bool
}
