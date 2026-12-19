package lifecycle

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/tree"
)

type Session struct {
	deps Deps
}

func NewSession(deps Deps) *Session {
	return &Session{deps: deps}
}

func (s *Session) Deps() Deps {
	return s.deps
}

func (s *Session) Tree(space string) (
	folders tree.Tree,
	err error,
) {
	return tree.Load(s.deps.Folders, space)
}
