package owned

import (
	"context"
	"errors"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type Set interface {
	Wrap(imports wit.Imports) (wrapped wit.Imports)
	Held() (held bool)
	ReleaseAll(ctx context.Context) (err error)
}

type set struct {
	mu   sync.Mutex
	live map[releasable]struct{}
}

func New() (owner Set) {
	return newSet()
}

func newSet() (owner *set) {
	return &set{live: map[releasable]struct{}{}}
}

func (owner *set) track(handle releasable) {
	owner.mu.Lock()
	defer owner.mu.Unlock()
	owner.live[handle] = struct{}{}
}

func (owner *set) forget(handle releasable) {
	owner.mu.Lock()
	defer owner.mu.Unlock()
	delete(owner.live, handle)
}

func (owner *set) Held() (held bool) {
	owner.mu.Lock()
	defer owner.mu.Unlock()
	return len(owner.live) > 0
}

func (owner *set) ReleaseAll(ctx context.Context) (err error) {
	for _, handle := range owner.drain() {
		err = errors.Join(err, handle.release(ctx))
	}
	return err
}

func (owner *set) drain() (handles []releasable) {
	owner.mu.Lock()
	defer owner.mu.Unlock()
	for handle := range owner.live {
		handles = append(handles, handle)
	}
	clear(owner.live)
	return handles
}

func (owner *set) Wrap(imports wit.Imports) (wrapped wit.Imports) {
	wrapped = imports
	if imports.Process != nil {
		wrapped.Process = ownedProcess{Process: imports.Process, owner: owner}
	}
	if imports.Operations != nil {
		wrapped.Operations = ownedOperations{Operations: imports.Operations, owner: owner}
	}
	return wrapped
}
