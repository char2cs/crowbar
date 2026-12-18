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
