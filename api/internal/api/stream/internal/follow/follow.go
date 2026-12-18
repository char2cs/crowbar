package follow

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const FollowTask = "stream.follow"

var ErrFollowOverflow = problem.New(problem.Unavailable, "stream: client fell behind while following")

type Follow struct {
	scope scope.Scope
	name  string
	out   FollowSink

	mu         sync.Mutex
	synced     bool
	closed     bool
	overflowed bool
}

func NewFollow(
	scope scope.Scope,
	out FollowSink,
) *Follow {
	return &Follow{scope: scope, name: scope.String(), out: out}
}

func (f *Follow) Run(
	ctx context.Context,
	src FollowAttacher,
	since int64,
) (
	err error,
) {
	attachErr := attachSafely(ctx, src, f.scope.Key, since, func(fr event.Frame) { f.emit(ctx, fr) })
	select {
	case <-ctx.Done():
		return nil
	default:
		return f.finish(ctx, attachErr)
	}
}

func attachSafely(
	ctx context.Context,
	src FollowAttacher,
	key string,
	since int64,
	emit func(f event.Frame),
) (
	err error,
) {
	defer safego.RecoverFn(FollowTask, func(recovered any) {
		err = fmt.Errorf("stream: follow panicked: %v", recovered)
	})
	return src.Attach(ctx, key, since, emit)
}

func (f *Follow) emit(
	ctx context.Context,
	fr event.Frame,
) {
	if !f.isSynced() && !f.out.Await(ctx) {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed || f.overflowed {
		return
	}
	fr.Scope = f.name
	f.closed = fr.T == event.FrameClosed
	if !f.push(fr) {
		f.overflowed = true
		return
	}
	f.synced = f.synced || fr.T == event.FrameSynced
}

func (f *Follow) isSynced() (synced bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.synced
}

func (f *Follow) push(
	fr event.Frame,
) (
	accepted bool,
) {
	if f.synced {
		return f.out.PushLive(fr)
	}
	return f.out.Push(fr)
}

func (f *Follow) finish(
	ctx context.Context,
	attachErr error,
) (
	err error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.overflowed {
		return fmt.Errorf("stream: follow %s: %w", f.name, ErrFollowOverflow)
	}
	if f.closed {
		return nil
	}
	f.closed = true
	if attachErr == nil {
		f.out.Push(event.Closed(f.name, event.ReasonResync, nil))
		return nil
	}
	if problem.CodeOf(attachErr) == problem.Internal {
		slog.WarnContext(ctx, "stream: follow", "scope", f.name, "err", attachErr)
	}
	f.out.Push(scope.Refusal(f.name, attachErr))
	return nil
}
