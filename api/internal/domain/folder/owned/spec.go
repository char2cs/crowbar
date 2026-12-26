package owned

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Spec struct {
	SpaceID   string
	Key       folder.Key
	Parent    folder.Key
	Path      string
	Style     style.Style
	State     folder.State
	ForThread thread.ID
}
