package filter

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type Filter interface {
	Hold(scope scope.Scope)
	Release(name string)
	Holds(name string) (held bool)
	Len() (n int)
	Wants(frame wire.Frame) (wanted bool)
	Resync(fact event.Fact) (frames []wire.Frame)
	Matching(fact event.Fact) (names []string)
}

type scopes struct {
	mu   sync.Mutex
	held map[string]scope.Scope
}

func New() Filter {
	return &scopes{held: map[string]scope.Scope{}}
}

func (f *scopes) Hold(
	scope scope.Scope,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.held[scope.String()] = scope
}

func (f *scopes) Release(
	name string,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.held, name)
}

func (f *scopes) Holds(
	name string,
) (
	held bool,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, held = f.held[name]
	return held
}

func (f *scopes) Len() (n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.held)
}

func (f *scopes) Wants(
	frame wire.Frame,
) (
	wanted bool,
) {
	return f.Holds(frame.Scope)
}
