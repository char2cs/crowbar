package file

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence/refcount"
)

type watches struct {
	locator Locator
	threads Viewer
	spaces  Viewer
	rows    Viewer
}

func NewWatches(
	locator Locator,
	threads Viewer,
	spaces Viewer,
	rows Viewer,
) refcount.Resource {
	return &watches{locator: locator, threads: threads, spaces: spaces, rows: rows}
}

func (w *watches) Start(
	ctx context.Context,
	id string,
) error {
	at, err := w.locator.Locate(ctx, id)
	if err != nil {
		return fmt.Errorf("stream: files %s: %w", id, err)
	}
	viewer := w.viewerOf(at)
	if err := viewer.Watch(ctx, id, id); err != nil {
		return fmt.Errorf("stream: watch files %s: %w", id, err)
	}
	return nil
}

func (w *watches) Stop(
	_ context.Context,
	id string,
) {
	w.threads.Unwatch(id)
	w.spaces.Unwatch(id)
	w.rows.Unwatch(id)
}

func (w *watches) viewerOf(
	at Location,
) Viewer {
	if at.Thread {
		return w.threads
	}
	if at.Row {
		return w.rows
	}
	return w.spaces
}
