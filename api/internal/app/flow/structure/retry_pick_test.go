package structure_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func TestRetry_OwnerActionRerunsUnderTheFailedOperation(t *testing.T) {
	agentOrigin, err := domain.NewOrigin(domain.OriginKindAgent, "claude")
	require.NoError(t, err)
	now := time.Now()
	w := newRetryWorld(failedFolder(""))
	w.operations.all = []domainoperation.Operation{
		failedOperation("old", "wt", domainoperation.Failed, domain.UserOrigin(), now.Add(-time.Hour)),
		failedOperation("recent", "wt", domainoperation.Lapsed, agentOrigin, now),
		failedOperation("elsewhere", "other", domainoperation.Failed, domain.UserOrigin(), now.Add(time.Hour)),
	}

	err = w.retrier().Retry(context.Background(), spaceID, "wt")

	require.NoError(t, err)
	assert.Equal(t, []string{"recent"}, w.operations.begun)
	assert.Equal(t, []string{"recent"}, w.operations.finished)
	require.Len(t, w.extensions.calls, 1)
	call := w.extensions.calls[0]
	assert.Equal(t, retryAction, call.action)
	assert.Equal(t, gitOwner, call.owner)
	assert.Equal(t, agentOrigin, call.origin)
	assert.Equal(t, domain.AttemptKey("recent", 2), call.call.IdempotencyKey)
	assert.Equal(t, extension.FolderKey("wt:wt"), call.call.RetryOf)
	assert.JSONEq(t, `{"step":"rebase"}`, string(call.call.RetryState))
	assert.Equal(t, "recent", call.call.Operation)
}

func TestRetry_OneAttemptAtATime(t *testing.T) {
	w := newRetryWorld(failedFolder(""))
	w.operations.all = []domainoperation.Operation{
		failedOperation("running", "wt", domainoperation.Running, domain.UserOrigin(), time.Now()),
	}

	err := w.retrier().Retry(context.Background(), spaceID, "wt")

	require.NoError(t, err)
	assert.Empty(t, w.extensions.calls)
	assert.Empty(t, w.operations.begun)
}
