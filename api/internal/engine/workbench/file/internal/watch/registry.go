package watch

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/safego"
)

const lingerDuration = 10 * time.Second

var ErrClosed = errors.New("watch: registry closed")

type Registry struct {
	build    ProcFactory
	newTimer TimerFactory
	commands chan command
	stopping chan struct{}
	done     chan struct{}
	cancel   context.CancelFunc
	live     sync.WaitGroup
}

func NewRegistry(
	ctx context.Context,
	build ProcFactory,
	newTimer TimerFactory,
) (
	r *Registry,
) {
	loopCtx, cancel := context.WithCancel(ctx)
	r = &Registry{
		build:    build,
		newTimer: newTimer,
		commands: make(chan command),
		stopping: make(chan struct{}),
		done:     make(chan struct{}),
		cancel:   cancel,
	}
	go r.loop(loopCtx)
	return r
}

func (r *Registry) Watch(
	path string,
	key string,
	ignoreGlobs []string,
	ignorePatterns []string,
) error {
	spec := Spec{
		Key:            key,
		Root:           path,
		IgnoreGlobs:    ignoreGlobs,
		IgnorePatterns: ignorePatterns,
		Owner:          ignoreGlobs != nil,
	}
	proc, err := r.build(spec)
	if err != nil {
		return fmt.Errorf("watch: build %s: %w", key, err)
	}
	return r.submit(func(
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
	r.cancel()
	<-r.done
}

func (r *Registry) loop(
	ctx context.Context,
) {
	defer close(r.done)
	defer safego.Recover("workbench.file.watch.registry")
	handles := make(map[string]*handle)
	defer r.shutdown(handles)
	for {
		select {
		case cmd := <-r.commands:
			cmd(ctx, handles)
		case <-ctx.Done():
			return
		}
	}
}

func (r *Registry) shutdown(
	handles map[string]*handle,
) {
	close(r.stopping)
	for _, h := range handles {
		h.stopTimer()
		h.halt()
	}
	r.live.Wait()
}

func (r *Registry) submit(
	cmd command,
) error {
	finished := make(chan struct{})
	run := func(
		ctx context.Context,
		handles map[string]*handle,
	) {
		defer close(finished)
		cmd(ctx, handles)
	}
	select {
	case r.commands <- run:
	case <-r.stopping:
		return ErrClosed
	}
	select {
	case <-finished:
		return nil
	case <-r.done:
		return ErrClosed
	}
}

func (r *Registry) post(
	cmd command,
) {
	if err := r.submit(cmd); err != nil {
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
	if h.spec.Owner {
		delete(handles, key)
		r.live.Go(h.halt)
		return
	}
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
