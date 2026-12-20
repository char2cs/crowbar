package reparent

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
)

type reparenter struct {
	session *lifecycle.Session
}

func New(session *lifecycle.Session) Runner {
	return &reparenter{session: session}
}
