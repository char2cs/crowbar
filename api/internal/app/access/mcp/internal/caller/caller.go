package caller

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Caller struct {
	ThreadID   string
	SpaceID    string
	ProviderID string
	Folder     folder.Folder
}
