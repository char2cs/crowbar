package detached

import (
	"context"
)

type Deleter interface {
	Folder(
		ctx context.Context,
		space string,
		id string,
	) error
	Thread(
		ctx context.Context,
		id string,
	) (
		deleted []string,
		err error,
	)
}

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
	space string,
	id string,
) error {
	return d.finisher.Finish(ctx, func(ctx context.Context) error {
		return d.flow.Folder(ctx, space, id)
	})
}

func (d *deletes) Thread(
	ctx context.Context,
	id string,
) (
	deleted []string,
	err error,
) {
	taken := make(chan []string, 1)
	err = d.finisher.Finish(ctx, func(ctx context.Context) error {
		gone, err := d.flow.Thread(ctx, id)
		taken <- gone
		return err
	})
	if err != nil {
		return nil, err
	}
	return <-taken, nil
}
