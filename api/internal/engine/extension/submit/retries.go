package submit

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension/submit"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type retries struct {
	calls   Calls
	actions Actions
}

func NewRetries(
	calls Calls,
	actions Actions,
) interface {
	Submit(
		ctx context.Context,
		call call.RetryCall,
	) (
		submit.Result,
		error,
	)
} {
	return &retries{calls: calls, actions: actions}
}

func (r *retries) Submit(
	ctx context.Context,
	invocation call.RetryCall,
) (
	result submit.Result,
	err error,
) {
	built, err := r.calls.CallIn(ctx, invocation.Space)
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
	return submitted(ctx, r.actions, invocation.Ext, invocation.Submit, invocation.Origin, built, invocation.Values)
}
