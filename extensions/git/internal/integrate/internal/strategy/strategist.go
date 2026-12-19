package strategy

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
)

type Strategist struct {
	session *lifecycle.Session
}

func New(session *lifecycle.Session) *Strategist {
	return &Strategist{session: session}
}
