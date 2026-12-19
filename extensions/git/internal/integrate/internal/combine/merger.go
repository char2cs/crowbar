package combine

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
)

type Merger struct {
	session *lifecycle.Session
}

func New(session *lifecycle.Session) *Merger {
	return &Merger{session: session}
}
