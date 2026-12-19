package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (w *Writer) Place(
	ctx context.Context,
	space string,
	thread thread.ID,
	at folder.Placement,
	working threadview.Working,
) error {
	_, err := w.send(ctx, PlaceThread(space, thread, at, working))
	return err
}

func (w *Writer) Drop(
	ctx context.Context,
	space string,
	thread thread.ID,
	working threadview.Working,
) error {
	_, err := w.send(ctx, DropThread(space, thread, working))
	return err
}
