package scope

import (
	"cmp"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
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

const threadPlace = "%s (thread %s)"

func (s ContextScope) Place() string {
	at := cmp.Or(s.Cwd, s.SpaceRoot, s.SpaceID)
	if s.ThreadID == "" {
		return at
	}
	return fmt.Sprintf(threadPlace, at, s.ThreadID)
}

const MigrateOrigin = "migrate"

func Migrating(
	origin model.Origin,
) bool {
	return origin.Kind() == event.OriginKindEvent && origin.Name() == MigrateOrigin
}
