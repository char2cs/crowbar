package reparent

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
)

type Reparenter struct {
	session *lifecycle.Session
}

func New(session *lifecycle.Session) *Reparenter {
	return &Reparenter{session: session}
}
