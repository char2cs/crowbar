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
	return r.watch(Spec{
		Key:            key,
		Root:           path,
		IgnoreGlobs:    ignoreGlobs,
		IgnorePatterns: ignorePatterns,
		Report:         model.ReportChanges,
	})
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
	})
}

func (r *Registry) watch(
	spec Spec,
) error {
	proc, err := r.build(spec)
	if err != nil {
		return fmt.Errorf("watch: build %s: %w", spec.Key, err)
	}
	return r.owner.Submit(func(
		ctx context.Context,
		handles map[string]*handle,
	) {
		r.apply(ctx, handles, spec, proc)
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
		h.stopTimer()
		h.halt()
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
) {
	previous, replacing := handles[spec.Key]
	if replacing {
		previous.stopTimer()
	}
	if replacing && previous.spec.same(spec) {
		return
	}
	procCtx, cancel := context.WithCancel(ctx)
	h := &handle{spec: spec, cancel: cancel, proc: proc}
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
		r.start(ctx, h)
		if previous != nil {
			previous.halt()
		}
	})
}

func (r *Registry) start(
	ctx context.Context,
	h *handle,
) {
	err := h.proc.Start(ctx)
	if err == nil || errors.Is(err, context.Canceled) {
		return
	}
	slog.WarnContext(ctx, "watch: start failed", "key", h.spec.Key, "err", err)
	r.post(func(
		_ context.Context,
		handles map[string]*handle,
	) {
		r.retire(handles, h)
	})
}

func (r *Registry) retire(
	handles map[string]*handle,
	h *handle,
) {
	if handles[h.spec.Key] != h {
		return
	}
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
		delete(handles, key)
		r.live.Go(h.halt)
	})
}
