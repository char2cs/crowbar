package inventory

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

type entryRecordList struct {
	registrations registrations
}

func NewRecordList(
	held registrations,
) RecordList {
	return &entryRecordList{registrations: held}
}

func (l *entryRecordList) List(
	ctx context.Context,
) (
	records []record.Entry,
	err error,
) {
	held, err := l.registrations.List(ctx)
	if err != nil {
		return nil, err
	}
	records = make([]record.Entry, 0, len(held))
	for _, stored := range held {
		records = append(records, *stored)
	}
	return records, nil
}
