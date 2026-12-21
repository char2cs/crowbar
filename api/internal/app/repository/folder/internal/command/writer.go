package command

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Writer struct {
	ax    asynx.Asynx[ledger.Aggregate]
	rows  store.Store
	blobs *blob.Store
	home  string
}

func NewWriter(
	ax asynx.Asynx[ledger.Aggregate],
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
	cmd asynxModels.Command[ledger.Aggregate],
) (
	asynxModels.Event[ledger.Aggregate],
	error,
) {
	evt, err := w.ax.SendWait(ctx, cmd)
	if errors.Is(err, tree.ErrUnchanged) {
		return asynxModels.Event[ledger.Aggregate]{}, nil
	}
	return evt, err
}

func (w *Writer) tree(
	ctx context.Context,
	cmd asynxModels.Command[ledger.Aggregate],
) (
	domaintree.Tree,
	error,
) {
	evt, err := w.send(ctx, cmd)
	if err != nil {
		return domaintree.Tree{}, err
	}
	if evt.AggregateID == "" {
		held, err := w.rows.Get(ctx, cmd.AggregateID())
		return held.Tree, err
	}
	return evt.Aggregate.Tree()
}

func (w *Writer) Forget(
	ctx context.Context,
	space string,
) error {
	held, err := w.rows.Get(ctx, space)
	if err != nil {
		return fmt.Errorf("folder: forget %s: %w", space, err)
	}
	err = w.ax.Forget(ctx, space)
	if err != nil && !errors.Is(err, asynxModels.ErrValidation) {
		return fmt.Errorf("folder: forget %s: %w", space, err)
	}
	if err = w.rows.Purge(ctx, space); err != nil {
		return fmt.Errorf("folder: forget %s: %w", space, err)
	}
	w.collect(ctx, blobRefs(held.Tree))
	return nil
}
