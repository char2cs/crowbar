package structure_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/operation"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const retryAction = "git.retry"

func TestFolderRetry_Run(t *testing.T) {
	tests := []struct {
		name      string
		action    string
		actionErr error
		wantErr   error
		wantCalls int
	}{
		{name: "reruns the failed folder through its owner", action: retryAction, wantCalls: 1},
		{name: "owner declares no retry", wantErr: structure.ErrRetryNotOffered},
		{name: "owner action failure is returned", action: retryAction, actionErr: errBoom, wantErr: errBoom, wantCalls: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extensions := newExtensions()
			extensions.retryAction = tt.action
			extensions.actionErr = tt.actionErr
			task := owned.Task{Folder: failedFolder(), Origin: event.UserOrigin()}

			err := structure.NewFolderRetry(extensions, extensions).Run(context.Background(), task)

			require.ErrorIs(t, err, tt.wantErr)
			require.Len(t, extensions.calls, tt.wantCalls)
		})
	}
}

func TestFolderRetry_RunCarriesTheAttemptToTheOwner(t *testing.T) {
	extensions := newExtensions()
	extensions.retryAction = retryAction
	task := owned.Task{
		Operation: operation.Operation{ID: "op"},
		Folder:    failedFolder(),
		Origin:    event.UserOrigin(),
		Key:       idempotency.AttemptKey("op", 2),
		State:     json.RawMessage(`{"step":"rebase"}`),
	}

	require.NoError(t, structure.NewFolderRetry(extensions, extensions).Run(context.Background(), task))

	require.Len(t, extensions.calls, 1)
	call := extensions.calls[0]
	assert.Equal(t, gitOwner, call.owner)
	assert.Equal(t, retryAction, call.action)
	assert.Equal(t, event.UserOrigin(), call.origin)
	assert.Equal(t, spaceID, call.call.SpaceID)
	assert.Equal(t, "wt", call.call.FolderID)
	assert.Equal(t, shape.FolderKey("wt:wt"), call.call.RetryOf)
	assert.Equal(t, idempotency.AttemptKey("op", 2), call.call.IdempotencyKey)
	assert.JSONEq(t, `{"step":"rebase"}`, string(call.call.RetryState))
	assert.Equal(t, "op", call.call.Operation)
}

func failedFolder() domainfolder.Folder {
	return domainfolder.Restore(
		domainfolder.Folder{ID: "wt", Space: spaceID, OwnerKey: "wt:wt", State: domainfolder.Failed("lapsed")},
		domainfolder.ExtensionOwner(gitOwner),
		"",
	)
}
