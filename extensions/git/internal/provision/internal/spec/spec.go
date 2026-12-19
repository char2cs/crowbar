package spec

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/style"
)

type Spec struct {
	Key       string
	Parent    *string
	Path      *string
	Style     style.Style
	State     State
	ForThread *string
}
