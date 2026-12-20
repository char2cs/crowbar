package commit

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
)

type committer struct {
	session *lifecycle.Session
}

func New(session *lifecycle.Session) Runner {
	return &committer{session: session}
}
