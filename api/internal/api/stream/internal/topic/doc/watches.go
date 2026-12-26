package doc

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence/refcount"
)

type watches struct {
	watcher Watcher
}

func NewWatches(
	watcher Watcher,
) refcount.Resource {
	return &watches{watcher: watcher}
}

func (w *watches) Start(
	_ context.Context,
	path string,
) error {
	if err := w.watcher.WatchFile(path); err != nil {
		return fmt.Errorf("stream: watch doc %s: %w", path, err)
	}
	return nil
}

func (w *watches) Stop(
	_ context.Context,
	path string,
) {
	w.watcher.UnwatchFile(path)
}
