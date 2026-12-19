package opener

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
)

type openService struct {
	store *store.Store
}

func (o *openService) Open(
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
