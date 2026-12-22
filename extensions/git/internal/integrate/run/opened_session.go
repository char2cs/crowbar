package run

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
)

type openedSession struct {
	deps lifecycle.Deps
}

func New(deps lifecycle.Deps) Session {
	return &openedSession{deps: deps}
}

func (s *openedSession) Deps() lifecycle.Deps {
	return s.deps
}

func (s *openedSession) Tree(space string) (
	folders lifecycle.Tree,
	err error,
) {
	return lifecycle.LoadTree(s.deps.Folders, space)
}
