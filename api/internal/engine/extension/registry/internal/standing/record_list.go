package standing

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/standing/internal/source"
)

type RecordList struct {
	lister source.Lister
}

func NewRecordList(
	lister source.Lister,
) *RecordList {
	return &RecordList{lister: lister}
}

func (l *RecordList) List(
	ctx context.Context,
) (
	records []record.Record,
	err error,
) {
	held, err := l.lister.List(ctx)
	if err != nil {
		return nil, err
	}
	records = make([]record.Record, 0, len(held))
	for _, stored := range held {
		records = append(records, *stored)
	}
	return records, nil
}
