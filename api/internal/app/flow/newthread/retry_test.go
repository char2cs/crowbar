package newthread_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

var errNeedsApproval = problem.New(problem.Conflict, "needs approval")

type retryRig struct {
	op          *domainoperation.Operation
	thread      agent.Thread
	tree        domaintree.Tree
	log         []string
	calls       []newthread.RetryCall
	stored      []fact.Intent
	starts      []newthread.StartInput
	failed      []error
	pulled      map[extension.ID]newthread.CreateFooter
	failing     map[extension.ID]error
	returned    string
	getErr      error
	beginErr    error
	startErr    error
	threadErr   error
	pullErr     error
	treeErr     error
	storeErr    error
	reviveErr   error
	placeFolder string
}

func (r *retryRig) Get(
	_ context.Context,
	_ string,
) (
	*domainoperation.Operation,
	error,
) {
	return r.op, r.getErr
}

func (r *retryRig) BeginAttempt(
	_ context.Context,
	id string,
) (
	idempotency.Key,
	error,
) {
	r.log = append(r.log, "begin")
	if r.beginErr != nil {
		return "", r.beginErr
	}
	r.op.State = domainoperation.Running
	r.op.Attempt++
	return r.op.AttemptKey(), nil
}

func (r *retryRig) Store(
	_ context.Context,
	_ string,
	intent fact.Intent,
) error {
	r.log = append(r.log, "store")
	r.stored = append(r.stored, intent)
	return r.storeErr
}

func (r *retryRig) Progress(
	_ context.Context,
	_ string,
	item domainoperation.Item,
) (
	domainoperation.Operation,
	error,
) {
	r.log = append(r.log, "progress:"+item.ID)
	r.op.Items = append(r.op.Items, item)
	return *r.op, nil
}

func (r *retryRig) Retry(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	r.log = append(r.log, "revive")
	r.thread.State = "pending"
	return r.thread, r.reviveErr
}

func (r *retryRig) Tree(
	_ context.Context,
	_ string,
) (
	folder.Snapshot,
	error,
) {
	return folder.Snapshot{Tree: r.tree}, r.treeErr
}

func (r *retryRig) Submit(
	_ context.Context,
	call newthread.RetryCall,
) (
	newthread.SubmitResult,
	error,
) {
	r.log = append(r.log, "submit:"+call.Ext.String())
	r.calls = append(r.calls, call)
	if err := r.failing[call.Ext]; err != nil {
		return newthread.SubmitResult{}, err
	}
	return newthread.SubmitResult{Folder: r.returned}, nil
}

func (r *retryRig) Entry(
	_ context.Context,
	in newthread.PullInput,
) (
	newthread.CreateFooter,
	error,
) {
	r.log = append(r.log, "pull:"+in.Ext.String())
	return r.pulled[in.Ext], r.pullErr
}

func (r *retryRig) Resolve(
	_ context.Context,
	in newthread.PlaceInput,
) (
	string,
	error,
) {
	r.log = append(r.log, "place:"+in.Owner.String())
	return r.placeFolder, nil
}

func (r *retryRig) Run(
	_ context.Context,
	in newthread.StartInput,
) (
	bool,
	error,
) {
	r.log = append(r.log, "start")
	r.starts = append(r.starts, in)
	return true, r.startErr
}

type retryFailer struct {
	rig *retryRig
}

func (f retryFailer) Run(
	_ context.Context,
	_ string,
	cause error,
) error {
	f.rig.log = append(f.rig.log, "fail")
	f.rig.failed = append(f.rig.failed, cause)
	f.rig.op.State = domainoperation.Failed
	return nil
}

func (r *retryRig) Thread(
	_ context.Context,
	_ string,
) (
	agent.Thread,
	error,
) {
	return r.thread, r.threadErr
}

type retryThreads struct {
	rig *retryRig
}

func (t retryThreads) Get(
	ctx context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	return t.rig.Thread(ctx, id)
}

func (t retryThreads) Retry(
	ctx context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	return t.rig.Retry(ctx, id)
}

func (r *retryRig) flow() *newthread.Retry {
	driver := newthread.NewRetryDriver(r, r, r, r, r, r)
	return newthread.NewRetry(r, r, retryThreads{rig: r}, retryThreads{rig: r}, driver, r, retryFailer{rig: r})
}

func (r *retryRig) retry(
	owner extension.ID,
	declared []extension.ID,
) (
	agent.Thread,
	error,
) {
	return r.flow().Run(context.Background(), newthread.RetryInput{Thread: threadID, Owner: owner, Declared: declared})
}

func newRetryRig(
	t *testing.T,
	footer []newthread.CreateFooter,
	items ...domainoperation.Item,
) *retryRig {
	t.Helper()
	values, err := json.Marshal(request(func(req *newthread.CreateRequest) {
		req.Folder = gitFolder
		req.Footer = footer
	}))
	require.NoError(t, err)
	tree := insertFolder(t, domaintree.Empty(spaceID), ownedFolder(t, gitFolder, "", "repo-key", domainfolder.Ready()), 0)
	return &retryRig{
		op: &domainoperation.Operation{
			ID:         threadID,
			Kind:       domainoperation.ThreadCreate,
			Space:      spaceID,
			State:      domainoperation.Failed,
			Attempt:    1,
			Origin:     event.UserOrigin(),
			Consent:    consent.DiscardWorkAtRisk,
			RetryState: json.RawMessage(`{"step":"added"}`),
			Action:     &call.Action{ID: domainoperation.ThreadCreate.String(), Target: threadID, Values: values},
			Items:      items,
		},
		thread:      agent.Thread{ID: threadID, State: "failed"},
		tree:        tree,
		pulled:      map[extension.ID]newthread.CreateFooter{},
		failing:     map[extension.ID]error{},
		placeFolder: "placed",
	}
}

func succeeded(
	entry newthread.CreateFooter,
) domainoperation.Item {
	return domainoperation.Item{ID: entry.Ext.String() + "/" + entry.Submit, State: domainoperation.Succeeded}
}

func TestRetryRun_ARunningAttemptIsReturned(t *testing.T) {
	t.Parallel()
	rig := newRetryRig(t, nil)
	rig.op.State = domainoperation.Running

	got, err := rig.retry(gitExt, nil)

	require.NoError(t, err)
	assert.Equal(t, threadID, got.ID)
	assert.Empty(t, rig.log)
}

func TestRetryRun_TheOwnersCallCarriesTheKeyOfTheFolderItWasCreatedIn(t *testing.T) {
	t.Parallel()
	owned := newthread.CreateFooter{Ext: gitExt, Submit: submitID}
	other := newthread.CreateFooter{Ext: otherExt, Submit: otherSubmit}
	rig := newRetryRig(t, []newthread.CreateFooter{owned, other})

	_, err := rig.retry(gitExt, nil)

	require.NoError(t, err)
	require.Len(t, rig.calls, 2)
	assert.Equal(t, "repo-key", rig.calls[0].OwnerKey)
	assert.Empty(t, rig.calls[1].OwnerKey)
}

func TestRetryRun_RevokedGrantFailsTheThreadAndApproveThenRetryRunsIt(t *testing.T) {
	t.Parallel()
	owned := newthread.CreateFooter{Ext: gitExt, Submit: submitID}
	rig := newRetryRig(t, []newthread.CreateFooter{owned})
	rig.failing[gitExt] = errNeedsApproval

	_, err := rig.retry(gitExt, nil)

	require.ErrorIs(t, err, errNeedsApproval)
	assert.Equal(t, domainoperation.Failed, rig.op.State)
	require.Len(t, rig.failed, 1)
	require.ErrorIs(t, rig.failed[0], errNeedsApproval)
	assert.Empty(t, rig.starts)

	delete(rig.failing, gitExt)
	_, err = rig.retry(gitExt, nil)

	require.NoError(t, err)
	assert.Equal(t, idempotency.AttemptKey(threadID, 3), rig.calls[1].Key)
	assert.Len(t, rig.starts, 1)
}

type retryRefusalCase struct {
	name      string
	configure func(*retryRig)
	wantErr   error
	wantLog   []string
}

func TestRetryRun_Refusals(t *testing.T) {
	t.Parallel()
	tests := []retryRefusalCase{
		{name: "a cancelled setup is not retried", configure: func(r *retryRig) { r.op.State = domainoperation.Cancelled }, wantErr: newthread.ErrNotRetryable},
		{name: "a finished setup is not retried", configure: func(r *retryRig) { r.op.State = domainoperation.Succeeded }, wantErr: newthread.ErrNotRetryable},
		{name: "another kind of operation is not retried", configure: func(r *retryRig) { r.op.Kind = "folder.remove" }, wantErr: newthread.ErrNotRetryable},
		{name: "a missing operation is not found", configure: func(r *retryRig) { r.op = nil }, wantErr: problem.ErrNotFound},
		{name: "an unreadable operation is an error", configure: func(r *retryRig) { r.getErr = errStore }, wantErr: errStore},
		{name: "an attempt that cannot begin is an error", configure: func(r *retryRig) { r.beginErr = errStore }, wantErr: errStore, wantLog: []string{"begin"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c retryRefusalCase) check(t *testing.T) {
	t.Parallel()
	rig := newRetryRig(t, nil)
	c.configure(rig)

	_, err := rig.retry(gitExt, nil)

	require.ErrorIs(t, err, c.wantErr)
	assert.Equal(t, c.wantLog, rig.log)
	assert.Empty(t, rig.failed)
}

type retryFailureCase struct {
	name      string
	footer    []newthread.CreateFooter
	configure func(*retryRig)
	wantErr   error
	wantJSON  bool
}

func TestRetryRun_FailuresFailTheThread(t *testing.T) {
	t.Parallel()
	owned := []newthread.CreateFooter{{Ext: gitExt, Submit: submitID}}
	tests := []retryFailureCase{
		{name: "an owner that fails", footer: owned, configure: func(r *retryRig) { r.failing[gitExt] = errStore }, wantErr: errStore},
		{name: "a contributor that fails", footer: []newthread.CreateFooter{{Ext: otherExt, Submit: otherSubmit}}, configure: func(r *retryRig) { r.failing[otherExt] = errStore }, wantErr: errStore},
		{name: "a pull that fails", configure: func(r *retryRig) { r.pullErr = errStore }, wantErr: errStore},
		{name: "a thread that cannot be reopened", footer: owned, configure: func(r *retryRig) { r.reviveErr = errStore }, wantErr: errStore},
		{name: "a thread that cannot be read", footer: owned, configure: func(r *retryRig) { r.threadErr = errStore }, wantErr: errStore},
		{name: "a start that fails", footer: owned, configure: func(r *retryRig) { r.startErr = errStore }, wantErr: errStore},
		{name: "an intent that is missing", footer: owned, configure: func(r *retryRig) { r.op.Action = nil }, wantErr: newthread.ErrNoIntent},
		{name: "an intent that is not JSON", footer: owned, configure: func(r *retryRig) { r.op.Action.Values = json.RawMessage(`{`) }, wantJSON: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c retryFailureCase) check(t *testing.T) {
	t.Parallel()
	rig := newRetryRig(t, c.footer)
	c.configure(rig)

	_, err := rig.retry(gitExt, nil)

	require.Error(t, err)
	assert.Len(t, rig.failed, 1)
	assert.Equal(t, domainoperation.Failed, rig.op.State)
	if c.wantJSON {
		var syntax *json.SyntaxError
		assert.ErrorAs(t, err, &syntax)
		return
	}
	require.ErrorIs(t, err, c.wantErr)
}
