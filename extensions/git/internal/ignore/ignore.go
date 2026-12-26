package ignore

import (
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/push"
)

func New(deps push.Deps) Syncer {
	return push.New(deps)
}
