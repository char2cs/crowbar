package extensionlife

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Canceller struct {
	files   QueueFiles
	settler QueueSettler
}

func NewCanceller(
	files QueueFiles,
	settler QueueSettler,
) *Canceller {
	return &Canceller{
		files:   files,
		settler: settler,
	}
}

func (c *Canceller) Cancel(
	ctx context.Context,
	id extension.ID,
) error {
	entries, err := c.files.Pending(ctx)
	if err != nil {
		return fmt.Errorf("extensionlife: cancel queued uninstall %s: %w", id, err)
	}
	failures := make([]error, 0, len(entries))
	for _, entry := range entries {
		failures = append(failures, c.cancelUninstall(entry, id))
	}
	return errors.Join(failures...)
}

func (c *Canceller) cancelUninstall(
	entry QueueEntry,
	id extension.ID,
) error {
	cancels := entry.Kind == QueuedUninstall && entry.ID == id && entry.Invalid == nil
	if !cancels {
		return nil
	}
	return c.settler.Discard(entry.Path)
}
