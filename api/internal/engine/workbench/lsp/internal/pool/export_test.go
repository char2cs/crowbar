package pool

func (s *Servers[S]) Acquire(
	cwd string,
	languageID string,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.pool[poolKey(cwd, languageID)]
	if !ok {
		return
	}
	e.refs++
}
