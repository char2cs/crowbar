package cancellation

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/entry"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/queue/port"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type queuedCanceller struct {
	files   port.QueueFiles
	settler port.QueueSettler
}

func New(
	files port.QueueFiles,
	settler port.QueueSettler,
) Canceller {
	return &queuedCanceller{
		files:   files,
		settler: settler,
	}
}

func (c *queuedCanceller) Cancel(
	ctx context.Context,
	id extension.ID,
) error {
	entries, err := c.files.Pending(ctx)
	if err != nil {
		return fmt.Errorf("extensionlife: cancel queued uninstall %s: %w", id, err)
	}
	failures := make([]error, 0, len(entries))
	for _, item := range entries {
		failures = append(failures, c.cancelUninstall(item, id))
	}
	return errors.Join(failures...)
}

func (c *queuedCanceller) cancelUninstall(
	item entry.QueueEntry,
	id extension.ID,
) error {
	cancels := item.Kind == entry.QueuedUninstall && item.ID == id && item.Invalid == nil
	if !cancels {
		return nil
	}
	return c.settler.Discard(item.Path)
}
