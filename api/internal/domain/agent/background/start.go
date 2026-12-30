package background

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/threadflow"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Start struct {
	Owner    extension.ID
	Key      string
	SpaceID  string
	Folder   folder.Key
	Title    string
	Prompt   string
	Provider string
	Model    string
	Effort   string
	Level    string
	Cwd      string
	Flow     threadflow.Ref
	Limit    time.Duration
}
