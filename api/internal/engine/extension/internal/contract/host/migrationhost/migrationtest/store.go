package migrationtest

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/migrationhost"
)

type memoryRecords struct {
	Records map[string]migrationhost.Record
	Failure error
}

func (m *memoryRecords) FindByKey(
	_ context.Context,
	id string,
) (
	*migrationhost.Record,
	error,
) {
	record, found := m.Records[id]
	if !found {
		return nil, m.Failure
	}
	return &record, m.Failure
}

func (m *memoryRecords) Save(
	_ context.Context,
	item migrationhost.Record,
) error {
	m.Records[item.Extension] = item
	return m.Failure
}

func (m *memoryRecords) Delete(
	_ context.Context,
	id string,
) error {
	delete(m.Records, id)
	return m.Failure
}

func NewMemoryRecords() *memoryRecords {
	return &memoryRecords{Records: map[string]migrationhost.Record{}}
}
