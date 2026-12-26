package pool

import (
	"context"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/launch"
)

func (s *Servers[S]) Release(
	_ context.Context,
	cwd string,
	languageID string,
) {
	departing, last := s.releaseOne(cwd, languageID)
	if !last {
		return
	}
	settle(cwd, departing)
}

func (s *Servers[S]) releaseOne(
	cwd string,
	languageID string,
) (
	departing departure[S],
	last bool,
) {
	key := poolKey(cwd, languageID)
	s.mu.Lock()
	defer s.mu.Unlock()
	e, found := s.pool[key]
	if !found {
		return departing, false
	}
	e.refs--
	if e.refs > 0 {
		return departing, false
	}
	return s.detach(cwd, key, e), true
}

func (s *Servers[S]) onServerExit(
	cwd string,
	languageID string,
) {
	departing, found := s.evict(cwd, languageID)
	if !found {
		return
	}
	settle(cwd, departing)
}

func (s *Servers[S]) evict(
	cwd string,
	languageID string,
) (
	departing departure[S],
	found bool,
) {
	key := poolKey(cwd, languageID)
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.pool[key]
	if !ok {
		return departing, false
	}
	return s.detach(cwd, key, e), true
}

func (s *Servers[S]) detach(
	cwd string,
	key string,
	e *entry[S],
) departure[S] {
	delete(s.pool, key)
	return departure[S]{
		srv:     e.srv,
		vacated: !s.hasCwd(cwd),
		notify:  s.onRelEmpty,
	}
}

func settle[S launch.Server](
	cwd string,
	departing departure[S],
) {
	closeServer(departing.srv)
	if departing.vacated && departing.notify != nil {
		departing.notify(cwd)
	}
}

func (s *Servers[S]) ReleaseWorkspace(
	_ context.Context,
	cwd string,
) {
	srvs, notify := s.takeCwd(cwd)
	for _, srv := range srvs {
		closeServer(srv)
	}
	if len(srvs) > 0 && notify != nil {
		notify(cwd)
	}
}

func (s *Servers[S]) takeCwd(
	cwd string,
) (
	srvs []S,
	notify func(cwd string),
) {
	prefix := cwd + poolKeySeparator
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, e := range s.pool {
		if strings.HasPrefix(key, prefix) {
			srvs = append(srvs, e.srv)
			delete(s.pool, key)
		}
	}
	return srvs, s.onRelEmpty
}

func (s *Servers[S]) hasCwd(
	cwd string,
) bool {
	prefix := cwd + poolKeySeparator
	for key := range s.pool {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return false
}

func (s *Servers[S]) Shutdown(
	_ context.Context,
) {
	for _, e := range s.drain() {
		closeServer(e.srv)
	}
}

func (s *Servers[S]) drain() map[string]*entry[S] {
	s.mu.Lock()
	defer s.mu.Unlock()
	drained := s.pool
	s.pool = make(map[string]*entry[S])
	return drained
}
