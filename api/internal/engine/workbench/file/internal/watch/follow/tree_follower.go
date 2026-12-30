package follow

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/owner"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/subtree"
)

const everything = "**"

type treeFollower struct {
	root    string
	build   Builder
	changed func(change filechange.Type)
	absent  bool

	mu       sync.Mutex
	cancel   context.CancelFunc
	started  bool
	stopped  bool
	done     chan struct{}
	retiring chan struct{}
	retire   func()
}

func NewTree(
	root string,
	build Builder,
	changed func(change filechange.Type),
) (
	followed Tree,
	err error,
) {
	if _, err := build(root, subtree.Anchor{}); err != nil {
		return nil, fmt.Errorf("watch: follow %s: %w", root, err)
	}
	retiring := make(chan struct{})
	return &treeFollower{
		root:     root,
		build:    build,
		changed:  changed,
		absent:   !resolve(root).present,
		done:     make(chan struct{}),
		retiring: retiring,
		retire:   sync.OnceFunc(func() { close(retiring) }),
	}, nil
}

func (f *treeFollower) Start(
	ctx context.Context,
) error {
	loopCtx, err := f.claim(ctx)
	if err != nil {
		return err
	}
	current, err := f.arm(loopCtx, f.build)
	if err != nil {
		f.cancel()
		close(f.done)
		return err
	}
	if f.absent && current.chain.present {
		f.changed(filechange.Created)
	}
	go f.follow(loopCtx, current)
	return nil
}

func (f *treeFollower) claim(
	ctx context.Context,
) (
	loopCtx context.Context,
	err error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.started {
		return nil, owner.ErrAlreadyStarted
	}
	if f.stopped {
		return nil, context.Canceled
	}
	f.started = true
	loopCtx, f.cancel = context.WithCancel(ctx)
	return loopCtx, nil
}

func (f *treeFollower) Retire() {
	f.halt()
	if !f.running() {
		return
	}
	f.retire()
	<-f.done
}

func (f *treeFollower) Stop() {
	f.halt()
	if !f.running() {
		return
	}
	f.cancel()
	<-f.done
}

func (f *treeFollower) halt() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stopped = true
}

func (f *treeFollower) running() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.started
}

func (f *treeFollower) arm(
	ctx context.Context,
	build Builder,
) (
	current armed,
	err error,
) {
	for settled := false; !settled; {
		current, settled, err = f.attempt(ctx, build)
		if err != nil {
			return armed{}, err
		}
	}
	return current, nil
}

func (f *treeFollower) attempt(
	ctx context.Context,
	build Builder,
) (
	current armed,
	settled bool,
	err error,
) {
	found := resolve(f.root)
	moved := make(chan struct{}, 1)
	tree, err := f.watcherOf(found, build, anchorFor(found, moved))
	if err != nil {
		return armed{}, false, fmt.Errorf("watch: follow %s: %w", f.root, err)
	}
	if err := tree.Start(ctx); err != nil {
		return armed{}, false, fmt.Errorf("watch: follow %s: %w", f.root, err)
	}
	if !resolve(f.root).same(found) {
		tree.Stop()
		return armed{}, false, nil
	}
	return armed{tree: tree, chain: found, moved: moved}, true, nil
}

func anchorFor(
	found chain,
	moved chan<- struct{},
) subtree.Anchor {
	return subtree.Anchor{Entries: found.entries, Moved: func() {
		select {
		case moved <- struct{}{}:
		default:
		}
	}}
}

func (f *treeFollower) watcherOf(
	found chain,
	build Builder,
	anchor subtree.Anchor,
) (
	tree Tree,
	err error,
) {
	if found.present {
		return build(found.at, anchor)
	}
	return lookout(found.at, anchor)
}

func lookout(
	dir string,
	anchor subtree.Anchor,
) (
	tree Tree,
	err error,
) {
	return subtree.New("", dir, []string{everything}, nil, model.ReportStale, nil, anchor)
}

func (f *treeFollower) follow(
	ctx context.Context,
	current armed,
) {
	defer close(f.done)
	defer safego.Recover("workbench.file.watch.follow")
	for more := true; more; {
		current, more = f.step(ctx, current)
	}
	current.tree.Stop()
}

func (f *treeFollower) step(
	ctx context.Context,
	current armed,
) (
	next armed,
	more bool,
) {
	select {
	case <-ctx.Done():
		return current, false
	case <-f.retiring:
		current.tree.Retire()
		return current, false
	case <-current.moved:
		return f.catchUp(ctx, current), true
	}
}

func (f *treeFollower) catchUp(
	ctx context.Context,
	current armed,
) (
	next armed,
) {
	current.tree.Stop()
	next, err := f.arm(ctx, f.build)
	if err != nil {
		f.warn(ctx, err)
		next, err = f.arm(ctx, lookout)
	}
	if err != nil {
		f.warn(ctx, err)
		return armed{tree: current.tree, chain: current.chain}
	}
	f.report(current.chain, next.chain)
	return next
}

func (f *treeFollower) warn(
	ctx context.Context,
	err error,
) {
	if ctx.Err() == nil {
		slog.WarnContext(ctx, "watch: follow again", "root", f.root, "err", err)
	}
}

func (f *treeFollower) report(
	was chain,
	is chain,
) {
	if is.present {
		f.changed(filechange.Created)
		return
	}
	if was.present {
		f.changed(filechange.Deleted)
	}
}
