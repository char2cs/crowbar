package owned

import (
	"context"
	"errors"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type tracker struct {
	mu   sync.Mutex
	live map[releasable]struct{}
}

func (owner *tracker) track(handle releasable) {
	owner.mu.Lock()
	defer owner.mu.Unlock()
	owner.live[handle] = struct{}{}
}

func (owner *tracker) forget(handle releasable) {
	owner.mu.Lock()
	defer owner.mu.Unlock()
	delete(owner.live, handle)
}

func (owner *tracker) Held() (held bool) {
	owner.mu.Lock()
	defer owner.mu.Unlock()
	return len(owner.live) > 0
}

func (owner *tracker) ReleaseAll(ctx context.Context) (err error) {
	for _, handle := range owner.drain() {
		err = errors.Join(err, handle.release(ctx))
	}
	return err
}

func (owner *tracker) drain() (handles []releasable) {
	owner.mu.Lock()
	defer owner.mu.Unlock()
	for handle := range owner.live {
		handles = append(handles, handle)
	}
	clear(owner.live)
	return handles
}

func (owner *tracker) Wrap(imports wit.Imports) (wrapped wit.Imports) {
	wrapped = imports
	if imports.Process != nil {
		wrapped.Process = ownedProcess{Process: imports.Process, owner: owner}
	}
	if imports.Operations != nil {
		wrapped.Operations = ownedOperations{Operations: imports.Operations, owner: owner}
	}
	return wrapped
}
