package fixture

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type Records struct {
	mu   sync.Mutex
	Rows map[string]threadrecord.Record
}

func NewRecords(
	rows map[string]threadrecord.Record,
) *Records {
	return &Records{Rows: rows}
}

func (r *Records) Get(
	_ context.Context,
	id string,
) (
	threadrecord.Record,
	error,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, ok := r.Rows[id]
	if !ok {
		return threadrecord.Record{}, fault.ErrDeleted
	}
	return record, nil
}

func (r *Records) SetSelection(
	_ context.Context,
	id string,
	model string,
	effort string,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	record := r.Rows[id]
	record.Model, record.Effort = model, effort
	r.Rows[id] = record
	return nil
}
