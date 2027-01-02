package listing

import (
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Folder struct {
	domainfolder.Folder
	ParentThread thread.ID
	OwnerEnabled bool
	FileWrite    FileWrite
}
