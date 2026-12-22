package pool

func (m *Servers[S]) Acquire(
	cwd string,
	languageID string,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.pool[poolKey(cwd, languageID)]
	if !ok {
		return
	}
	e.refs++
}
