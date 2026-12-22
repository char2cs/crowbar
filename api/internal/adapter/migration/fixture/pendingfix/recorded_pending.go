package pendingfix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/folderfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/pendingplan/pending"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type recordedPending struct {
	*folderfix.RecordedFolders
	Operations map[string]operation.Operation
	FailOnce   bool
}

func (r *recordedPending) Open(
	context.Context,
	home.Home,
) (
	pending.Session,
	error,
) {
	return r, nil
}

func (r *recordedPending) PutOperation(
	_ context.Context,
	op operation.Operation,
) error {
	if r.FailOnce {
		r.FailOnce = false
		return ErrOperationRefused
	}
	r.Puts = append(r.Puts, "operation:"+op.ID)
	r.Operations[op.ID] = op
	return nil
}
