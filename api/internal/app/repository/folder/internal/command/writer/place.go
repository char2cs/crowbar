package writer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/place"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (w *Writer) Place(
	ctx context.Context,
	space string,
	thread domainthread.ID,
	at folder.Placement,
	working threadview.Working,
) error {
	_, err := w.send(ctx, place.PlaceThread(space, thread, at, working))
	return err
}

func (w *Writer) Drop(
	ctx context.Context,
	space string,
	thread domainthread.ID,
	working threadview.Working,
) error {
	_, err := w.send(ctx, place.DropThread(space, thread, working))
	return err
}
