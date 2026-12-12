package registry

import "context"

type RecordList struct {
	registry *Registry
}

func NewRecordList(
	registry *Registry,
) *RecordList {
	return &RecordList{registry: registry}
}

func (l *RecordList) List(
	ctx context.Context,
) (
	records []Record,
	err error,
) {
	held, err := l.registry.List(ctx)
	if err != nil {
		return nil, err
	}
	records = make([]Record, 0, len(held))
	for _, record := range held {
		records = append(records, *record)
	}
	return records, nil
}
