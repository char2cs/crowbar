package standing

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/source"
)

type RecordList interface {
	List(
		ctx context.Context,
	) (
		records []record.Entry,
		err error,
	)
}

type recordList struct {
	lister source.Lister
}

func NewRecordList(
	lister source.Lister,
) RecordList {
	return &recordList{lister: lister}
}

func (l *recordList) List(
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
