package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type ContextScope struct {
	HostID      string
	SpaceID     string
	SpaceRoot   string
	FolderID    string
	FolderKey   model.FolderKey
	ThreadID    domain.ThreadID
	OwnedFolder model.FolderKey
	Cwd         string
	TraceID     domain.TraceID
}
