package refcount

import (
	"context"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/core/safego"
)

const startTask = "stream.start"

type Holder struct {
	byKind map[subscription.Kind][]Resource

	mu       sync.Mutex
	slots    map[refcountHeld]*refcountSlot
	stopping map[refcountHeld]chan struct{}
}

func New(
	byKind map[subscription.Kind][]Resource,
) *Holder {
	return &Holder{
		byKind:   byKind,
		slots:    map[refcountHeld]*refcountSlot{},
		stopping: map[refcountHeld]chan struct{}{},
	}
}

func (r *Holder) Hold(
	ctx context.Context,
	scope subscription.Scope,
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

func (r *Holder) Release(
	ctx context.Context,
	scope subscription.Scope,
) {
	r.releaseEach(ctx, r.byKind[scope.Kind], scope.Key)
}

func (r *Holder) releaseEach(
	ctx context.Context,
	resources []Resource,
	key string,
) {
	for _, res := range resources {
		r.releaseOne(ctx, refcountHeld{res: res, key: key})
	}
}

func (r *Holder) holdOne(
	ctx context.Context,
	k refcountHeld,
) (
	err error,
) {
	s, starter, previous := r.join(k)
	if starter {
		go r.start(context.WithoutCancel(ctx), k, s, previous)
	}
	select {
	case <-s.started:
		return s.err
	case <-ctx.Done():
		return r.abandon(ctx, k, s)
	}
}

func (r *Holder) start(
	ctx context.Context,
	k refcountHeld,
	s *refcountSlot,
	previous chan struct{},
) {
	if previous != nil {
		<-previous
	}
	done := r.conclude(k, s, startSafely(ctx, k))
	if done == nil {
		return
	}
	k.res.Stop(ctx, k.key)
	r.settle(k, done)
}

func startSafely(
	ctx context.Context,
	k refcountHeld,
) (
	err error,
) {
	defer safego.RecoverFn(startTask, func(recovered any) {
		err = fmt.Errorf("stream: start %s panicked: %v", k.key, recovered)
	})
	return k.res.Start(ctx, k.key)
}

func (r *Holder) conclude(
	k refcountHeld,
	s *refcountSlot,
	err error,
) (
	abandoned chan struct{},
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	defer close(s.started)
	s.err = err
	if err == nil && s.holders > 0 {
		return nil
	}
	delete(r.slots, k)
	if err != nil {
		return nil
	}
	abandoned = make(chan struct{})
	r.stopping[k] = abandoned
	return abandoned
}

func (r *Holder) abandon(
	ctx context.Context,
	k refcountHeld,
	s *refcountSlot,
) (
	err error,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	select {
	case <-s.started:
		return s.err
	default:
	}
	s.holders--
	return fmt.Errorf("stream: hold %s: %w", k.key, ctx.Err())
}

func (r *Holder) join(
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

func (r *Holder) releaseOne(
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

func (r *Holder) leave(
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

func (r *Holder) settle(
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
