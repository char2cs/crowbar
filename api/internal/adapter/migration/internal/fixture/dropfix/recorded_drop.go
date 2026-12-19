package dropfix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/drop"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type RecordedDrop struct {
	Operations map[string]operation.Operation
	Puts       []string
	Legacy     int
	FailPut    bool
	FailLegacy bool
	OpenErr    error
	Closed     int
}

func (r *RecordedDrop) Open(
	context.Context,
	home.Home,
) (
	drop.Session,
	error,
) {
	return r, r.OpenErr
}

func (r *RecordedDrop) PutOperation(
	_ context.Context,
	op operation.Operation,
) error {
	if r.FailPut {
		r.FailPut = false
		return ErrDropRefused
	}
	r.Puts = append(r.Puts, op.ID)
	r.Operations[op.ID] = op
	return nil
}

func (r *RecordedDrop) DropLegacy(
	context.Context,
) error {
	if r.FailLegacy {
		r.FailLegacy = false
		return ErrDropLegacy
	}
	r.Legacy++
	return nil
}

func (r *RecordedDrop) Close() error {
	r.Closed++
	return nil
}
