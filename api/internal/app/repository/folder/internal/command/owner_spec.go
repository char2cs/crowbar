package command

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type OwnerSpec struct {
	Parent    string
	Path      string
	Style     style.Style
	State     folder.State
	ForThread thread.ID
}
