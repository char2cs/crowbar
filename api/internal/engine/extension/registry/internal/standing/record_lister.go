package standing

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/source"
)

type recordLister struct {
	lister source.Lister
}

func NewRecordList(
	lister source.Lister,
) interface {
	List(
		ctx context.Context,
	) (
		records []record.Entry,
		err error,
	)
} {
	return &recordLister{lister: lister}
}

func (l *recordLister) List(
	ctx context.Context,
) (
	records []record.Entry,
	err error,
) {
	held, err := l.lister.List(ctx)
	if err != nil {
		return nil, err
	}
	records = make([]record.Entry, 0, len(held))
	for _, stored := range held {
		records = append(records, *stored)
	}
	return records, nil
}
