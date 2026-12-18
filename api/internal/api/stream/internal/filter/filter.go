package filter

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Filter struct {
	mu   sync.Mutex
	held map[string]scope.Scope
}

func NewFilter() *Filter {
	return &Filter{held: map[string]scope.Scope{}}
}

func (f *Filter) Hold(
	scope scope.Scope,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.held[scope.String()] = scope
}

func (f *Filter) Release(
	name string,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.held, name)
}

func (f *Filter) Holds(
	name string,
) (
	held bool,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, held = f.held[name]
	return held
}

func (f *Filter) Len() (n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.held)
}

func (f *Filter) Wants(
	frame event.Frame,
) (
	wanted bool,
) {
	return f.Holds(frame.Scope)
}
