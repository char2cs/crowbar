package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Allocations struct {
	look store.Lookup
}

func NewAllocations(
	look store.Lookup,
) *Allocations {
	return &Allocations{look: look}
}

func (l *Allocations) Allocated(
	ctx context.Context,
	extension domainextension.ID,
	space string,
) (
	paths []string,
	err error,
) {
	held, err := l.look.OfSpace(ctx, space)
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
