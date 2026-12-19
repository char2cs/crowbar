package refcount

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
)

type Holder interface {
	Hold(ctx context.Context, scope scope.Scope) (err error)
	Release(ctx context.Context, scope scope.Scope)
}

type counter struct {
	byKind map[scope.Kind][]Resource

	mu       sync.Mutex
	slots    map[refcountHeld]*refcountSlot
	stopping map[refcountHeld]chan struct{}
}

func New(
	byKind map[scope.Kind][]Resource,
) Holder {
	return &counter{
		byKind:   byKind,
		slots:    map[refcountHeld]*refcountSlot{},
		stopping: map[refcountHeld]chan struct{}{},
	}
}

func (r *counter) Hold(
	ctx context.Context,
	scope scope.Scope,
) (
	err error,
) {
	resources := r.byKind[scope.Kind]
	for i, res := range resources {
		if err := r.holdOne(ctx, refcountHeld{res: res, key: scope.Key}); err != nil {
			r.releaseEach(ctx, resources[:i], scope.Key)
			return err
		}
	}
	return nil
}

func (r *counter) Release(
	ctx context.Context,
	scope scope.Scope,
) {
	r.releaseEach(ctx, r.byKind[scope.Kind], scope.Key)
}

func (r *counter) releaseEach(
	ctx context.Context,
	resources []Resource,
	key string,
) {
	for _, res := range resources {
		r.releaseOne(ctx, refcountHeld{res: res, key: key})
	}
}

func (r *counter) holdOne(
	ctx context.Context,
	k refcountHeld,
) (
	err error,
) {
	s, starter, previous := r.join(k)
	if !starter {
		<-s.started
		return s.err
	}
	if previous != nil {
		<-previous
	}
	s.err = k.res.Start(ctx, k.key)
	if s.err != nil {
		r.drop(k, s)
	}
	close(s.started)
	return s.err
}

func (r *counter) join(
	k refcountHeld,
) (
	s *refcountSlot,
	starter bool,
	previous chan struct{},
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s, ok := r.slots[k]; ok {
		s.holders++
		return s, false, nil
	}
	s = &refcountSlot{holders: 1, started: make(chan struct{})}
	r.slots[k] = s
	return s, true, r.stopping[k]
}

func (r *counter) drop(
	k refcountHeld,
	s *refcountSlot,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.slots[k] == s {
		delete(r.slots, k)
	}
}

func (r *counter) releaseOne(
	ctx context.Context,
	k refcountHeld,
) {
	done, last := r.leave(k)
	if !last {
		return
	}
	k.res.Stop(ctx, k.key)
	r.settle(k, done)
}

func (r *counter) leave(
	k refcountHeld,
) (
	done chan struct{},
	last bool,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.slots[k]
	if !ok {
		return nil, false
	}
	s.holders--
	if s.holders > 0 {
		return nil, false
	}
	delete(r.slots, k)
	done = make(chan struct{})
	r.stopping[k] = done
	return done, true
}

func (r *counter) settle(
	k refcountHeld,
	done chan struct{},
) {
	r.mu.Lock()
	if r.stopping[k] == done {
		delete(r.stopping, k)
	}
	r.mu.Unlock()
	close(done)
}
