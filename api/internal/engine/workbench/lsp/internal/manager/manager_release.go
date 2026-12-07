package manager

import (
	"context"
	"strings"
)

func (m *Manager[S]) Acquire(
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

func (m *Manager[S]) Release(
	_ context.Context,
	cwd string,
	languageID string,
) {
	departing, last := m.releaseOne(cwd, languageID)
	if !last {
		return
	}
	settle(cwd, departing)
}

func (m *Manager[S]) releaseOne(
	cwd string,
	languageID string,
) (
	departing departure[S],
	last bool,
) {
	key := poolKey(cwd, languageID)
	m.mu.Lock()
	defer m.mu.Unlock()
	e, found := m.pool[key]
	if !found {
		return departing, false
	}
	e.refs--
	if e.refs > 0 {
		return departing, false
	}
	return m.detach(cwd, key, e), true
}

func (m *Manager[S]) onServerExit(
	cwd string,
	languageID string,
) {
	departing, found := m.evict(cwd, languageID)
	if !found {
		return
	}
	settle(cwd, departing)
}

func (m *Manager[S]) evict(
	cwd string,
	languageID string,
) (
	departing departure[S],
	found bool,
) {
	key := poolKey(cwd, languageID)
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.pool[key]
	if !ok {
		return departing, false
	}
	return m.detach(cwd, key, e), true
}

func (m *Manager[S]) detach(
	cwd string,
	key string,
	e *entry[S],
) departure[S] {
	delete(m.pool, key)
	return departure[S]{
		srv:     e.srv,
		vacated: !m.hasCwd(cwd),
		notify:  m.onRelEmpty,
	}
}

func settle[S Server](
	cwd string,
	departing departure[S],
) {
	closeServer(departing.srv)
	if departing.vacated && departing.notify != nil {
		departing.notify(cwd)
	}
}

func (m *Manager[S]) ReleaseWorkspace(
	_ context.Context,
	cwd string,
) {
	srvs, notify := m.takeCwd(cwd)
	for _, srv := range srvs {
		closeServer(srv)
	}
	if len(srvs) > 0 && notify != nil {
		notify(cwd)
	}
}

func (m *Manager[S]) takeCwd(
	cwd string,
) (
	srvs []S,
	notify func(cwd string),
) {
	prefix := cwd + poolKeySeparator
	m.mu.Lock()
	defer m.mu.Unlock()
	for key, e := range m.pool {
		if strings.HasPrefix(key, prefix) {
			srvs = append(srvs, e.srv)
			delete(m.pool, key)
		}
	}
	return srvs, m.onRelEmpty
}

func (m *Manager[S]) hasCwd(
	cwd string,
) bool {
	prefix := cwd + poolKeySeparator
	for key := range m.pool {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return false
}

func (m *Manager[S]) Shutdown(
	_ context.Context,
) {
	for _, e := range m.drain() {
		closeServer(e.srv)
	}
}

func (m *Manager[S]) drain() map[string]*entry[S] {
	m.mu.Lock()
	defer m.mu.Unlock()
	drained := m.pool
	m.pool = make(map[string]*entry[S])
	return drained
}
