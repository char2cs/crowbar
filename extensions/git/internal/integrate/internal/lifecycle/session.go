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
