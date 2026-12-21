package submit

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/submit"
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
		call call.RetryCall,
	) (
		submit.Result,
		error,
	)
} {
	return &retries{host: host}
}

func (r *retries) Submit(
	ctx context.Context,
	invocation call.RetryCall,
) (
	result submit.Result,
	err error,
) {
	built, err := r.host.CallIn(ctx, invocation.Space)
	if err != nil {
		return result, err
	}
	consent := invocation.Consent
	built.FolderID = invocation.Folder
	built.FolderKey = model.FolderKey(invocation.OwnerKey)
	built.ThreadID = invocation.Thread
	built.PendingThreadID = invocation.Pending
	built.RetryOf = model.FolderKey(invocation.RetryOf)
	built.RetryState = invocation.RetryState
	built.IdempotencyKey = invocation.Key
	built.Operation = invocation.Operation
	built.Consent = &consent
	return submitted(ctx, r.host, invocation.Ext, invocation.Submit, invocation.Origin, built, invocation.Values)
}
