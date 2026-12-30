package courier

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Errand struct {
	Extension extension.ID
	Event     string
	SpaceID   string
	FolderKey model.FolderKey
	ThreadID  thread.ID
	Payload   string
	Receipt   string
	From      Keeper
}
