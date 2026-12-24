package registry

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/owner"
)

const lingerDuration = 10 * time.Second

type Registry struct {
	build func(
		spec Spec,
	) (
		Proc,
		error,
	)
	newTimer func(
		d time.Duration,
		fn func(),
	) Timer
	owner *owner.Owner[map[string]*handle]
	live  sync.WaitGroup
}

func NewRegistry(
	ctx context.Context,
	build func(
		spec Spec,
	) (
		Proc,
		error,
	),
	newTimer func(
		d time.Duration,
		fn func(),
	) Timer,
) (
	r *Registry,
) {
	r = &Registry{build: build, newTimer: newTimer}
	r.owner = owner.New(ctx, "workbench.file.watch.registry", make(map[string]*handle), r.shutdown)
	return r
}

func (r *Registry) Watch(
	path string,
	key string,
	ignoreGlobs []string,
	ignorePatterns []string,
) error {
	outcome := make(chan error, 1)
	err := r.watch(Spec{
		Key:            key,
		Root:           path,
		IgnoreGlobs:    ignoreGlobs,
		IgnorePatterns: ignorePatterns,
		Report:         model.ReportChanges,
	}, outcome)
	if err != nil {
		return err
	}
	if err := <-outcome; err != nil {
		return owner.StartFailure("watch: workspace tree", err)
	}
	return nil
}

func (r *Registry) WatchFolder(
	path string,
	key string,
	ignoreGlobs []string,
	ignorePatterns []string,
) error {
	return r.watch(Spec{
		Key:            key,
		Root:           path,
		IgnoreGlobs:    ignoreGlobs,
		IgnorePatterns: ignorePatterns,
		Report:         model.ReportStale,
	}, nil)
}

func (r *Registry) watch(
	spec Spec,
	waiter chan<- error,
) error {
	proc, err := r.build(spec)
	if err != nil {
		return fmt.Errorf("watch: build %s: %w", spec.Key, err)
	}
	return r.owner.Submit(func(
		ctx context.Context,
		handles map[string]*handle,
	) {
		r.apply(ctx, handles, spec, proc, waiter)
	})
}

func (r *Registry) Unwatch(
	key string,
) {
	r.post(func(
		_ context.Context,
		handles map[string]*handle,
	) {
		r.release(handles, key)
	})
}

func (r *Registry) Close() {
	r.owner.Close()
}

func (r *Registry) shutdown(
	handles map[string]*handle,
) {
	for _, h := range handles {
		h.answer(owner.ErrClosed)
		h.stopTimer()
		h.halter()()
	}
	r.live.Wait()
}

func (r *Registry) post(
	cmd func(context.Context, map[string]*handle),
) {
	if err := r.owner.Submit(cmd); err != nil {
		slog.Debug("watch: command dropped", "err", err)
	}
}

func (r *Registry) apply(
	ctx context.Context,
	handles map[string]*handle,
	spec Spec,
	proc Proc,
	waiter chan<- error,
) {
	previous, replacing := handles[spec.Key]
	if replacing {
		previous.stopTimer()
	}
	if replacing && previous.spec.same(spec) {
		previous.await(waiter)
		return
	}
	procCtx, cancel := context.WithCancel(ctx)
	h := &handle{spec: spec, cancel: cancel, proc: proc, previous: previous, started: make(chan struct{})}
	if replacing {
		h.waiters, previous.waiters = previous.waiters, nil
	}
	h.await(waiter)
	handles[spec.Key] = h
	r.launch(procCtx, h, previous)
}

func (r *Registry) launch(
	ctx context.Context,
	h *handle,
	previous *handle,
) {
	r.live.Go(func() {
		defer safego.Recover("workbench.file.watch.start")
		if r.start(ctx, h) && previous != nil {
			r.takeOver(h)
		}
	})
}

func (r *Registry) takeOver(
	h *handle,
) {
	var replaced []*handle
	r.post(func(
		context.Context,
		map[string]*handle,
	) {
		replaced = h.replaced()
	})
	for _, held := range replaced {
		held.handOver()
	}
	r.post(func(
		context.Context,
		map[string]*handle,
	) {
		h.previous = nil
	})
}

func (r *Registry) start(
	ctx context.Context,
	h *handle,
) (
	settled bool,
) {
	err := startSafely(ctx, h.proc)
	if err != nil && !errors.Is(err, context.Canceled) {
		slog.WarnContext(ctx, "watch: start failed", "key", h.spec.Key, "err", err)
	}
	r.post(func(
		closing context.Context,
		handles map[string]*handle,
	) {
		if closing.Err() != nil {
			return
		}
		retired := r.finish(handles, h, err)
		settled = retired || err == nil
	})
	return settled
}

func startSafely(
	ctx context.Context,
	proc Proc,
) (
	err error,
) {
	defer safego.RecoverFn("workbench.file.watch.start", func(recovered any) {
		err = fmt.Errorf("watch: start panicked: %v", recovered)
	})
	return proc.Start(ctx)
}

func (r *Registry) finish(
	handles map[string]*handle,
	h *handle,
	err error,
) (
	retired bool,
) {
	if handles[h.spec.Key] != h {
		return false
	}
	h.answer(err)
	if err == nil {
		return false
	}
	r.retire(handles, h)
	return true
}

func (r *Registry) retire(
	handles map[string]*handle,
	h *handle,
) {
	delete(handles, h.spec.Key)
	h.stopTimer()
	r.live.Go(h.halt)
}

func (r *Registry) release(
	handles map[string]*handle,
	key string,
) {
	h, ok := handles[key]
	if !ok {
		return
	}
	h.stopTimer()
	h.gen++
	gen := h.gen
	h.timer = r.newTimer(lingerDuration, func() { r.expire(key, gen) })
}

func (r *Registry) expire(
	key string,
	gen uint64,
) {
	r.post(func(
		_ context.Context,
		handles map[string]*handle,
	) {
		h, ok := handles[key]
		if !ok || !h.lingeringAt(gen) {
			return
		}
		h.answer(context.Canceled)
		delete(handles, key)
		r.live.Go(h.halter())
	})
}
