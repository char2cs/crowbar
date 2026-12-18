package owned

import (
	"context"
	"errors"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type handleSet struct {
	mu   sync.Mutex
	live map[releasable]struct{}
}

func New() (set *handleSet) {
	return &handleSet{live: map[releasable]struct{}{}}
}

func (set *handleSet) track(handle releasable) {
	set.mu.Lock()
	defer set.mu.Unlock()
	set.live[handle] = struct{}{}
}

func (set *handleSet) forget(handle releasable) {
	set.mu.Lock()
	defer set.mu.Unlock()
	delete(set.live, handle)
}

func (set *handleSet) Held() (held bool) {
	set.mu.Lock()
	defer set.mu.Unlock()
	return len(set.live) > 0
}

func (set *handleSet) ReleaseAll(ctx context.Context) (err error) {
	for _, handle := range set.drain() {
		err = errors.Join(err, handle.release(ctx))
	}
	return err
}

func (set *handleSet) drain() (handles []releasable) {
	set.mu.Lock()
	defer set.mu.Unlock()
	for handle := range set.live {
		handles = append(handles, handle)
	}
	clear(set.live)
	return handles
}

func (set *handleSet) Wrap(imports wit.Imports) (wrapped wit.Imports) {
	wrapped = imports
	if imports.Process != nil {
		wrapped.Process = ownedProcess{Process: imports.Process, owner: set}
	}
	if imports.Operations != nil {
		wrapped.Operations = ownedOperations{Operations: imports.Operations, owner: set}
	}
	return wrapped
}
