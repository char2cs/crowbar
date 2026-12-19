package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/submit"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Retries struct {
	extension *Extension
}

func NewRetries(
	extension *Extension,
) *Retries {
	return &Retries{extension: extension}
}

func (r *Retries) Submit(
	ctx context.Context,
	call call.RetryCall,
) (
	result submit.Result,
	err error,
) {
	built, err := r.extension.callIn(ctx, call.Space)
	if err != nil {
		return result, err
	}
	consent := call.Consent
	built.FolderID = call.Folder
	built.FolderKey = model.FolderKey(call.OwnerKey)
	built.ThreadID = call.Thread
	built.PendingThreadID = call.Pending
	built.RetryOf = model.FolderKey(call.RetryOf)
	built.RetryState = call.RetryState
	built.IdempotencyKey = call.Key
	built.Operation = call.Operation
	built.Consent = &consent
	return r.extension.submit(ctx, call.Ext, call.Submit, call.Origin, built, call.Values)
}
