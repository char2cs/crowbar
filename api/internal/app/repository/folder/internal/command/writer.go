package command

import (
	"context"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Writer struct {
	ax    asynx.Asynx[store.Aggregate]
	rows  store.Store
	blobs *blob.Store
	home  string
}

func NewWriter(
	ax asynx.Asynx[store.Aggregate],
	rows store.Store,
	blobs *blob.Store,
	home string,
) *Writer {
	return &Writer{ax: ax, rows: rows, blobs: blobs, home: home}
}

func (w *Writer) Close(
	ctx context.Context,
) error {
	return w.ax.Shutdown(ctx)
}

func (w *Writer) send(
	ctx context.Context,
	cmd asynxModels.Command[store.Aggregate],
) (
	asynxModels.Event[store.Aggregate],
	error,
) {
	return w.ax.SendWait(ctx, cmd)
}

func (w *Writer) tree(
	ctx context.Context,
	cmd asynxModels.Command[store.Aggregate],
) (
	folder.Tree,
	error,
) {
	evt, err := w.send(ctx, cmd)
	if err != nil {
		return folder.Tree{}, err
	}
	return evt.Aggregate.Tree()
}
