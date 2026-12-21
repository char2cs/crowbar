package incoming

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"

	"github.com/fsnotify/fsnotify"
)

const changesBuffer = 1

func (i *Incoming) Watch(
	ctx context.Context,
) (
	changes <-chan struct{},
	err error,
) {
	if err = os.MkdirAll(i.dir, layout.DirMode); err != nil {
		return nil, err
	}
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	if err = watcher.Add(i.dir); err != nil {
		i.close(ctx, watcher)
		return nil, err
	}
	relayed := make(chan struct{}, changesBuffer)
	go i.relay(ctx, watcher, relayed)
	return relayed, nil
}

func (i *Incoming) relay(
	ctx context.Context,
	watcher *fsnotify.Watcher,
	relayed chan<- struct{},
) {
	defer close(relayed)
	defer i.close(ctx, watcher)
	for {
		if !i.step(ctx, watcher, relayed) {
			return
		}
	}
}

func (i *Incoming) step(
	ctx context.Context,
	watcher *fsnotify.Watcher,
	relayed chan<- struct{},
) bool {
	select {
	case <-ctx.Done():
		return false
	case event, open := <-watcher.Events:
		notify(event, relayed)
		return open
	case failure, open := <-watcher.Errors:
		i.warn(ctx, failure)
		return open
	}
}

func (i *Incoming) warn(
	ctx context.Context,
	failure error,
) {
	if failure != nil {
		i.logger.WarnContext(ctx, "incoming: watch", "err", failure)
	}
}

func notify(
	event fsnotify.Event,
	relayed chan<- struct{},
) {
	if strings.HasPrefix(filepath.Base(event.Name), layout.TempPrefix) || !event.Has(fsnotify.Create) {
		return
	}
	select {
	case relayed <- struct{}{}:
	default:
	}
}

func (i *Incoming) close(
	ctx context.Context,
	watcher *fsnotify.Watcher,
) {
	if err := watcher.Close(); err != nil {
		i.logger.WarnContext(ctx, "incoming: close watcher", "err", err)
	}
}
