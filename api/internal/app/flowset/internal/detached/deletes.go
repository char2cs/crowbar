package detached

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
)

type deletes struct {
	flow     Deleter
	finisher Finisher
}

func NewDeletes(
	flow Deleter,
	finisher Finisher,
) Deleter {
	return &deletes{flow: flow, finisher: finisher}
}

func (d *deletes) Folder(
	ctx context.Context,
	req structure.DeleteRequest,
) error {
	return d.finisher.Finish(ctx, func(ctx context.Context) error {
		return d.flow.Folder(ctx, req)
	})
}

func (d *deletes) Thread(
	ctx context.Context,
	req structure.DeleteRequest,
) (
	deleted []string,
	err error,
) {
	taken := make(chan []string, 1)
	err = d.finisher.Finish(ctx, func(ctx context.Context) error {
		gone, err := d.flow.Thread(ctx, req)
		taken <- gone
		return err
	})
	if err != nil {
		return nil, err
	}
	return <-taken, nil
}
