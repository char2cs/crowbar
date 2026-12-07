package folder

import "github.com/char2cs/crowbar/api/internal/domain"

type Update struct {
	Rev       uint64
	Parent    string
	Path      string
	Style     Style
	State     State
	ForThread domain.ThreadID
}
