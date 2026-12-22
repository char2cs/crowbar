package lifecycle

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
	folders Tree,
	err error,
) {
	return LoadTree(s.deps.Folders, space)
}
