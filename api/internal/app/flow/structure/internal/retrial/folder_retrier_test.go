package retrial_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/retrial"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const (
	spaceID  = "s1"
	gitOwner = extension.ID("git")
)

var errBoom = errors.New("boom")

type actionCall struct {
	owner  extension.ID
	action string
	origin event.Origin
	call   shape.CallContext
	values string
}

type extensionsFake struct {
	retryAction string
	actionErr   error
	calls       []actionCall
}

func (f *extensionsFake) RetryAction(
	extension.ID,
) (
	action string,
	declared bool,
) {
	return f.retryAction, f.retryAction != ""
}

func (f *extensionsFake) Action(
	_ context.Context,
	id extension.ID,
	action string,
	origin event.Origin,
	call shape.CallContext,
	values string,
) (
	result wittypes.ActionResult,
	err error,
) {
	f.calls = append(f.calls, actionCall{owner: id, action: action, origin: origin, call: call, values: values})
	return wittypes.ActionResult{}, f.actionErr
}

const retryAction = "git.retry"

const spaceRoot = "/space"

type spacesFake struct{}

func (spacesFake) Get(
	_ context.Context,
	id string,
) (
	space.Space,
	error,
) {
	return space.Space{ID: id, Root: spaceRoot}, nil
}

func TestFolderRetry_Run(t *testing.T) {
	tests := []struct {
		name      string
		action    string
		actionErr error
		wantErr   error
		wantCalls int
	}{
		{name: "reruns the failed folder through its owner", action: retryAction, wantCalls: 1},
		{name: "owner declares no retry", wantErr: retrial.ErrRetryNotOffered},
		{name: "owner action failure is returned", action: retryAction, actionErr: errBoom, wantErr: errBoom, wantCalls: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extensions := &extensionsFake{}
			extensions.retryAction = tt.action
			extensions.actionErr = tt.actionErr
			task := owned.Task{Folder: failedFolder(), Origin: event.UserOrigin()}

			err := retrial.New(extensions, extensions, spacesFake{}).Run(context.Background(), task)

			require.ErrorIs(t, err, tt.wantErr)
			require.Len(t, extensions.calls, tt.wantCalls)
		})
	}
}

func TestFolderRetry_RunCarriesTheAttemptToTheOwner(t *testing.T) {
	extensions := &extensionsFake{}
	extensions.retryAction = retryAction
	task := owned.Task{
		Operation: operation.Operation{ID: "op"},
		Folder:    failedFolder(),
		Origin:    event.UserOrigin(),
		Key:       idempotency.AttemptKey("op", 2),
		State:     json.RawMessage(`{"step":"rebase"}`),
	}

	require.NoError(t, retrial.New(extensions, extensions, spacesFake{}).Run(context.Background(), task))

	require.Len(t, extensions.calls, 1)
	call := extensions.calls[0]
	assert.Equal(t, gitOwner, call.owner)
	assert.Equal(t, retryAction, call.action)
	assert.Equal(t, event.UserOrigin(), call.origin)
	assert.Equal(t, spaceID, call.call.SpaceID)
	assert.Equal(t, spaceRoot, call.call.SpaceRoot)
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

var _ reconcile.RetryRunner = retrial.FolderRetry(nil)
