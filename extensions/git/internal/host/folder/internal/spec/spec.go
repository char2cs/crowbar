package spec

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/style"
)

type Spec struct {
	SpaceID   string
	Key       string
	Parent    *string
	Path      *string
	Style     style.Style
	State     State
	ForThread *string
}
