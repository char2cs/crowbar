package submit

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type retries struct {
	host Host
}

func NewRetries(
	host Host,
) interface {
	Submit(
		ctx context.Context,
		call operation.RetryCall,
	) (
		domain.SubmitResult,
		error,
	)
} {
	return &retries{host: host}
}

func (r *retries) Submit(
	ctx context.Context,
	call operation.RetryCall,
) (
	result domain.SubmitResult,
	err error,
) {
	built, err := r.host.CallIn(ctx, call.Space)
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
	return submitted(ctx, r.host, call.Ext, call.Submit, call.Origin, built, call.Values)
}
