package command

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type OwnerSpec struct {
	Parent    string
	Path      string
	Style     folder.Style
	State     folder.State
	ForThread domain.ThreadID
}
