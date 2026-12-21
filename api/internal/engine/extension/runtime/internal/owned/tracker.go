package owned

import (
	"context"
	"errors"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/owned/internal/lease"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/owned/internal/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/owned/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type tracker struct {
	mu   sync.Mutex
	live map[lease.Handle]struct{}
}

func (owner *tracker) Track(handle lease.Handle) {
	owner.mu.Lock()
	defer owner.mu.Unlock()
	owner.live[handle] = struct{}{}
}

func (owner *tracker) Forget(handle lease.Handle) {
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
		err = errors.Join(err, handle.Release(ctx))
	}
	return err
}

func (owner *tracker) drain() (handles []lease.Handle) {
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
		wrapped.Process = process.Wrap(imports.Process, owner)
	}
	if imports.Operations != nil {
		wrapped.Operations = operation.Wrap(imports.Operations, owner)
	}
	return wrapped
}
