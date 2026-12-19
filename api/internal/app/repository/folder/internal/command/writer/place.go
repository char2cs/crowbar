package writer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/place"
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
	_, err := w.send(ctx, place.PlaceThread(space, thread, at, working))
	return err
}

func (w *Writer) Drop(
	ctx context.Context,
	space string,
	thread domain.ThreadID,
	working folder.Working,
) error {
	_, err := w.send(ctx, place.DropThread(space, thread, working))
	return err
}
