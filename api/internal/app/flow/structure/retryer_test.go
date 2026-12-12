package structure_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

const retryAction = "git.retry"

type operationsFake struct {
	all      []domainoperation.Operation
	begun    []string
	finished []string
	failed   []string
	err      error
}

func (f *operationsFake) Snapshot(
	context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return f.all, f.err
}

func (f *operationsFake) BeginAttempt(
	_ context.Context,
	id string,
) (
	domain.IdempotencyKey,
	error,
) {
	f.begun = append(f.begun, id)
	return domain.AttemptKey(id, 2), f.err
}

func (f *operationsFake) Finish(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	f.finished = append(f.finished, id)
	return domainoperation.Operation{}, nil
}

func (f *operationsFake) Fail(
	_ context.Context,
	id string,
	_ error,
) (
	domainoperation.Operation,
	error,
) {
	f.failed = append(f.failed, id)
	return domainoperation.Operation{}, nil
}

type createsFake struct {
	threads []domain.ThreadID
	err     error
}

func (f *createsFake) Retry(
	_ context.Context,
	thread domain.ThreadID,
) error {
	f.threads = append(f.threads, thread)
	return f.err
}

type retryWorld struct {
	moveWorld
	operations *operationsFake
	creates    *createsFake
}

func failedFolder(
	forThread domain.ThreadID,
) domainfolder.Folder {
	return domainfolder.Restore(
		domainfolder.Folder{ID: "wt", Space: spaceID, OwnerKey: "wt:wt", State: domainfolder.Failed("lapsed")},
		domainfolder.ExtensionOwner(gitOwner),
		forThread,
	)
}

func newRetryWorld(
	folders ...domainfolder.Folder,
) *retryWorld {
	w := newMoveWorld(append(folders, user("plain", "")), nil)
	w.extensions.retryAction = retryAction
	return &retryWorld{moveWorld: *w, operations: &operationsFake{}, creates: &createsFake{}}
}

func (w *retryWorld) retrier() *structure.Retryer {
	return structure.NewRetryer(w.repo, w.operations, w.operations, w.operations, w.extensions, w.creates)
}

func failedOperation(
	id string,
	folder string,
	state domainoperation.State,
	origin domain.Origin,
	updated time.Time,
) domainoperation.Operation {
	return domainoperation.Operation{
		ID:         id,
		Folder:     folder,
		State:      state,
		Origin:     origin,
		RetryState: json.RawMessage(`{"step":"rebase"}`),
		UpdatedAt:  updated,
	}
}

func TestRetry_FailedActionFailsTheOperationAgain(t *testing.T) {
	w := newRetryWorld(failedFolder(""))
	w.operations.all = []domainoperation.Operation{failedOperation("op", "wt", domainoperation.Failed, domain.UserOrigin(), time.Now())}
	w.extensions.actionErr = errBoom

	err := w.retrier().Retry(context.Background(), spaceID, "wt")

	require.ErrorIs(t, err, errBoom)
	assert.Equal(t, []string{"op"}, w.operations.failed)
	assert.Empty(t, w.operations.finished)
}

func TestRetry_FolderFailedWithoutAnOperationRerunsTheActionAlone(t *testing.T) {
	w := newRetryWorld(failedFolder(""))

	err := w.retrier().Retry(context.Background(), spaceID, "wt")

	require.NoError(t, err)
	require.Len(t, w.extensions.calls, 1)
	call := w.extensions.calls[0]
	assert.Equal(t, domain.UserOrigin(), call.origin)
	assert.Equal(t, extension.FolderKey("wt:wt"), call.call.RetryOf)
	assert.Empty(t, call.call.IdempotencyKey)
	assert.Empty(t, w.operations.begun)
}

func TestRetry_OpenThreadCreateIsRetriedThroughItsThread(t *testing.T) {
	tests := []struct {
		name  string
		state domainoperation.State
	}{
		{"running", domainoperation.Running},
		{"failed", domainoperation.Failed},
		{"lapsed", domainoperation.Lapsed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newRetryWorld(failedFolder("t1"))
			w.operations.all = []domainoperation.Operation{
				{ID: "create", Kind: domainoperation.ThreadCreate, Thread: "t1", State: tc.state},
			}

			err := w.retrier().Retry(context.Background(), spaceID, "wt")

			require.NoError(t, err)
			assert.Equal(t, []domain.ThreadID{"t1"}, w.creates.threads)
			assert.Empty(t, w.extensions.calls)
		})
	}
}

func TestRetry_SettledThreadCreateFallsBackToTheOwnerAction(t *testing.T) {
	w := newRetryWorld(failedFolder("t1"))
	w.operations.all = []domainoperation.Operation{
		{ID: "create", Kind: domainoperation.ThreadCreate, Thread: "t1", State: domainoperation.Succeeded},
	}

	err := w.retrier().Retry(context.Background(), spaceID, "wt")

	require.NoError(t, err)
	assert.Empty(t, w.creates.threads)
	assert.Len(t, w.extensions.calls, 1)
}

func TestRetry_NotOffered(t *testing.T) {
	tests := []struct {
		name     string
		id       string
		prepare  func(*retryWorld)
		wantErr  error
		wantCode problem.Code
	}{
		{"user folder", "plain", nil, structure.ErrRetryNotOffered, problem.Conflict},
		{"folder that is not failed", "fine", nil, structure.ErrRetryNotOffered, problem.Conflict},
		{"owner declares no retry", "wt", func(w *retryWorld) { w.extensions.retryAction = "" }, structure.ErrRetryNotOffered, problem.Conflict},
		{"owner is off", "wt", func(w *retryWorld) { w.extensions.catalogue = catalogueOn() }, structure.ErrOwnerOff, problem.Unavailable},
		{"unknown folder", "nope", nil, nil, problem.NotFound},
		{"tree unavailable", "wt", func(w *retryWorld) { w.repo.err = errBoom }, errBoom, problem.Internal},
		{"operations unavailable", "wt", func(w *retryWorld) { w.operations.err = errBoom }, errBoom, problem.Internal},
		{"thread retry fails", "wt", func(w *retryWorld) { retryThroughThread(w) }, errBoom, problem.Internal},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := prepared(newRetryWorld(failedFolder("t1"), ownedBy("fine", "", gitOwner, "wt:fine")), tc.prepare)

			err := w.retrier().Retry(context.Background(), spaceID, tc.id)

			require.Error(t, err)
			assert.Equal(t, tc.wantCode, problem.CodeOf(err))
			requireIsWhenSet(t, err, tc.wantErr)
			assert.Empty(t, w.extensions.calls)
		})
	}
}

func retryThroughThread(
	w *retryWorld,
) {
	w.operations.all = []domainoperation.Operation{
		{ID: "create", Kind: domainoperation.ThreadCreate, Thread: "t1", State: domainoperation.Failed},
	}
	w.creates.err = errBoom
}
