package commit

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
)

type Committer struct {
	*lifecycle.Session
}
