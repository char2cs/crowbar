package folder

import "github.com/char2cs/crowbar/api/internal/domain"

type Spec struct {
	SpaceID   string
	Key       Key
	Parent    Key
	Path      string
	Style     Style
	State     State
	ForThread domain.ThreadID
}
