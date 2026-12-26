package terminal

func (e *Engine) ListSessions() []string {
	return e.reg.IDs()
}
