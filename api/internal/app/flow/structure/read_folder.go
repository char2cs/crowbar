package structure

import (
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type ReadFolder struct {
	domainfolder.Folder
	OwnerEnabled bool
	FileWrite    ReadFileWrite
}
