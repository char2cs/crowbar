package retry

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
)

type Retrier struct {
	session *lifecycle.Session
}

func New(session *lifecycle.Session) *Retrier {
	return &Retrier{session: session}
}
