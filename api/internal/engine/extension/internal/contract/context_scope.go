package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type ContextScope struct {
	HostID      string
	SpaceID     string
	SpaceRoot   string
	FolderID    string
	FolderKey   model.FolderKey
	ThreadID    thread.ID
	OwnedFolder model.FolderKey
	Cwd         string
	TraceID     trace.ID
}

const MigrateOrigin = "migrate"
