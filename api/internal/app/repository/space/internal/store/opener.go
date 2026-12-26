package store

import (
	"context"
	"fmt"
)

type Opener struct {
	store *Store
}

func (o *Opener) Open(
	ctx context.Context,
) (
	ids []string,
	err error,
) {
	listed, err := o.store.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("space repository: open: %w", err)
	}
	for _, s := range listed {
		ids = append(ids, s.ID)
	}
	return ids, nil
}

func NewOpener(
	rows *Store,
) *Opener {
	return &Opener{store: rows}
}
