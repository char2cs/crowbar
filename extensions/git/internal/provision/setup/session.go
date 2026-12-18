package setup

type Session struct {
	Deps Deps
}

func NewSession(deps Deps) *Session {
	return &Session{Deps: deps}
}
