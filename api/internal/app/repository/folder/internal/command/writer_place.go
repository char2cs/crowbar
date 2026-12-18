package command

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func (w *Writer) Place(
	ctx context.Context,
	space string,
	thread domain.ThreadID,
	at folder.Placement,
	working folder.Working,
) error {
	_, err := w.send(ctx, PlaceThread(space, thread, at, working))
	return err
}

func (w *Writer) Drop(
	ctx context.Context,
	space string,
	thread domain.ThreadID,
	working folder.Working,
) error {
	held, err := w.rows.Get(ctx, space)
	if err != nil {
		return fmt.Errorf("folder: drop %s: %w", thread, err)
	}
	if _, placed := held.Tree.Placement(thread); !placed {
		return nil
	}
	_, err = w.send(ctx, DropThread(space, thread, working))
	return err
}
