package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
)

type AllocationLister struct {
	rows store.Store
}

func (r *Repository) Allocations() *AllocationLister {
	return &AllocationLister{rows: r.rows}
}

func (l *AllocationLister) Allocated(
	ctx context.Context,
	extension extension.ID,
	space string,
) (
	paths []string,
	err error,
) {
	held, err := l.rows.Get(ctx, space)
	if err != nil {
		return nil, err
	}
	for _, record := range held.Allocations {
		if record.Extension == string(extension) {
			paths = append(paths, record.Path)
		}
	}
	return paths, nil
}
