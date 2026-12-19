package commit

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
)

type Committer struct {
	session *lifecycle.Session
}

func New(session *lifecycle.Session) *Committer {
	return &Committer{session: session}
}
