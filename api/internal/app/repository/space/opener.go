package space

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
)

type Opener struct {
	store *store.Store
}

func NewOpener(
	db *gorm.DB,
) (
	*Opener,
	error,
) {
	rows, err := store.New(db)
	if err != nil {
		return nil, fmt.Errorf("space repository: opener: %w", err)
	}
	return &Opener{store: rows}, nil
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
