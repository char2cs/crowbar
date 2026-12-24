package retrial_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/creation"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/failure"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/launch"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/provisioning"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrial"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

var errNotPending = problem.New(problem.Conflict, "thread: not pending")

var errUndeliverable = problem.New(problem.FailedDependency, "provider process exited during startup")

type engineThreads struct {
	record    agent.Thread
	delivered []string
	refusals  int
	during    func()
	revived   func()
}

func (e *engineThreads) Get(
	_ context.Context,
	_ string,
) (
	agent.Thread,
	error,
) {
	if e.record.ID == "" {
		return agent.Thread{}, problemNotFound()
	}
	return e.record, nil
}

func (e *engineThreads) Create(
	_ context.Context,
	spec agent.ThreadSpec,
) (
	agent.Thread,
	error,
) {
	e.record = agent.Thread{ID: spec.ID, State: "pending", Prompt: spec.Prompt}
	return e.record, nil
}

func (e *engineThreads) Start(
	_ context.Context,
	id string,
) (
	agent.Thread,
	error,
) {
	if e.record.State == "ready" {
		return e.record, fmt.Errorf("thread: start %s: %w", id, agent.ErrThreadStarted)
	}
	if e.record.State != "pending" {
		return agent.Thread{}, errNotPending
	}
	e.record.State = "ready"
	if e.during != nil {
		e.during()
	}
	if e.refusals > 0 {
		e.refusals--
		e.record.State, e.record.Reason = "failed", problem.Of(errUndeliverable).Message
		return e.record, fmt.Errorf("thread: start %s: deliver: %w", id, errUndeliverable)
	}
	e.delivered = append(e.delivered, e.record.Prompt)
	return e.record, nil
}

func (e *engineThreads) Fail(
	_ context.Context,
	_ string,
	reason string,
) (
	agent.Thread,
	error,
) {
	if e.record.State != "failed" {
		e.record.State, e.record.Reason = "failed", reason
	}
	return e.record, nil
}

func (e *engineThreads) Retry(
	_ context.Context,
	_ string,
) (
	agent.Thread,
	error,
) {
	e.record.State, e.record.Reason = "pending", ""
	if e.revived != nil {
		e.revived()
	}
	return e.record, nil
}

type operationLog struct {
	op domainoperation.Operation
}

func (l *operationLog) Start(
	_ context.Context,
	spec fact.Spec,
) (
	domainoperation.Operation,
	error,
) {
	op, err := domainoperation.Operation{
		ID: spec.ID, Kind: spec.Kind, Space: spec.Subject.Space, State: domainoperation.Accepted,
		Origin: spec.Origin, Action: spec.Intent.Action,
	}.Start(time.Now())
	l.op = op
	return op, err
}

func (l *operationLog) Finish(
	_ context.Context,
	_ string,
) (
	domainoperation.Operation,
	error,
) {
	return l.settle(l.op.Succeed(time.Now()))
}

func (l *operationLog) Fail(
	_ context.Context,
	_ string,
	cause error,
) (
	domainoperation.Operation,
	error,
) {
	return l.settle(l.op.Fail(time.Now(), problem.Of(cause)))
}

func (l *operationLog) settle(
	op domainoperation.Operation,
	err error,
) (
	domainoperation.Operation,
	error,
) {
	l.op = op
	return op, err
}

func (l *operationLog) Get(
	_ context.Context,
	_ string,
) (
	*domainoperation.Operation,
	error,
) {
	op := l.op
	return &op, nil
}

func (l *operationLog) Open(
	_ context.Context,
	_ domainoperation.Kind,
	_ string,
) (
	[]domainoperation.Operation,
	error,
) {
	if !l.op.State.Open() {
		return nil, nil
	}
	return []domainoperation.Operation{l.op}, nil
}

func (l *operationLog) BeginAttempt(
	_ context.Context,
	_ string,
) (
	idempotency.Key,
	error,
) {
	_, err := l.settle(l.op.Retry(time.Now()))
	return l.op.AttemptKey(), err
}

func (l *operationLog) Progress(
	_ context.Context,
	_ string,
	item domainoperation.Item,
) (
	domainoperation.Operation,
	error,
) {
	if !l.op.State.Open() {
		return l.op, problem.ErrConflict
	}
	l.op.Items = append(l.op.Items, item)
	return l.op, nil
}

func (l *operationLog) Store(
	_ context.Context,
	_ string,
	_ fact.Intent,
) error {
	return nil
}

type delivery struct {
	threads    *engineThreads
	operations *operationLog
	create     creation.Creator
	start      launch.Starter
	retry      retrial.Retrier
	folders    *retryRig
	provision  provisioning.Provisioner
}

func newDelivery(
	t *testing.T,
	refusals int,
) delivery {
	t.Helper()
	threads, operations := &engineThreads{refusals: refusals}, &operationLog{}
	user, err := domainfolder.New(userDir, spaceID, domainfolder.UserOwner(), "")
	require.NoError(t, err)
	user.Style.Label = "Notes"
	owned := insertFolder(t, domaintree.Empty(spaceID), ownedFolder(t, gitFolder, "", "repo-key", domainfolder.Ready()), 0)
	tree := insertFolder(t, owned, user, 1)
	folders := &retryRig{tree: tree}
	extensions := declaredExtensions{}
	fail := failure.New(threads, operations)
	start := launch.New(folders, operations, operations, operations, threads, fail)
	unused := &retryRig{}
	driver := retrial.NewDriver(operations, operations, folders, unused, unused, unused)
	return delivery{
		threads:    threads,
		operations: operations,
		create:     creation.New(threads, threads, operations, operations, folders, extensions, fail),
		start:      start,
		retry:      retrial.New(operations, operations, threads, threads, driver, start, fail, operations),
		folders:    folders,
		provision:  provisioning.New(noContributors{}, keptFolder{}, start, fail),
	}
}

type noContributors struct{}

func (noContributors) Of(
	_ context.Context,
	_ string,
	_ string,
) (
	request.Contributors,
	error,
) {
	return request.Contributors{}, nil
}

type keptFolder struct{}

func (keptFolder) Run(
	_ context.Context,
	in input.Submission,
) (
	request.Outcome,
	error,
) {
	return request.Outcome{Folder: in.Request.Folder}, nil
}

func (d delivery) again(
	t *testing.T,
) (
	agent.Thread,
	error,
) {
	t.Helper()
	return d.retry.Run(t.Context(), input.Retry{Thread: threadID})
}

func (d delivery) requireBothFailed(
	t *testing.T,
) {
	t.Helper()
	require.Equal(t, "failed", d.threads.record.State)
	require.Equal(t, domainoperation.Failed, d.operations.op.State)
	require.NotNil(t, d.operations.op.Error)
	require.Equal(t, d.threads.record.Reason, d.operations.op.Error.Message)
}

func TestCreate_AnUndeliveredPromptCanBeRetried(t *testing.T) {
	tests := []struct {
		name     string
		folder   string
		refusals int
		deliver  func(t *testing.T, d delivery)
	}{
		{name: "started at once", folder: userDir, refusals: 1, deliver: createAtOnce},
		{name: "started after its folder was provisioned", folder: gitFolder, refusals: 1, deliver: createThenProvision},
		{name: "refused again on retry", folder: userDir, refusals: 2, deliver: createAtOnce},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := newDelivery(t, tc.refusals)
			_, err := d.create.Create(t.Context(), createRequest(inFolder(tc.folder)))
			require.NoError(t, err)
			tc.deliver(t, d)
			d.requireBothFailed(t)
			require.NoError(t, d.start.Heard(t.Context(), event.Fact{Name: event.FolderChanged, Space: spaceID, Target: gitFolder}))
			d.requireBothFailed(t)

			d.refuseAgain(t, tc.refusals-1)
			d.threads.during = d.retryWhileDelivering(t)
			got, err := d.again(t)

			require.NoError(t, err)
			assert.Equal(t, "ready", got.State)
			assert.Equal(t, []string{"hello"}, d.threads.delivered)
			assert.Equal(t, domainoperation.Succeeded, d.operations.op.State)
		})
	}
}

func (d delivery) refuseAgain(
	t *testing.T,
	times int,
) {
	t.Helper()
	for range times {
		_, err := d.again(t)
		require.ErrorIs(t, err, errUndeliverable)
		d.requireBothFailed(t)
	}
}

func (d delivery) retryWhileDelivering(
	t *testing.T,
) func() {
	t.Helper()
	return func() {
		second, err := d.again(t)
		require.NoError(t, err)
		assert.Equal(t, threadID, second.ID)
	}
}

func inFolder(
	folder string,
) func(*request.Request) {
	return func(req *request.Request) {
		req.Folder = folder
	}
}

func createAtOnce(
	_ *testing.T,
	_ delivery,
) {
}

func createThenProvision(
	t *testing.T,
	d delivery,
) {
	t.Helper()
	require.Equal(t, "pending", d.threads.record.State)
	err := d.provision.Run(t.Context(), createRequest(inFolder(gitFolder)))
	require.ErrorIs(t, err, errUndeliverable)
}

type startOrder struct {
	name string
	hold func(
		d delivery,
		folderChange func(),
	)
}

func (o startOrder) check(
	t *testing.T,
) {
	d := newDelivery(t, 1)
	_, err := d.create.Create(t.Context(), createRequest(inFolder(gitFolder)))
	require.NoError(t, err)
	createThenProvision(t, d)
	d.requireBothFailed(t)
	placed, err := d.folders.tree.InsertThread(thread.ID(threadID), domainfolder.Placement{Folder: gitFolder}, 0)
	require.NoError(t, err)
	d.folders.tree = placed
	o.hold(d, func() {
		require.NoError(t, d.start.Heard(t.Context(), event.Fact{Name: event.FolderChanged, Space: spaceID, Target: gitFolder}))
	})

	got, err := d.again(t)

	require.NoError(t, err)
	assert.Equal(t, "ready", got.State)
	assert.Equal(t, []string{"hello"}, d.threads.delivered)
	assert.Equal(t, domainoperation.Succeeded, d.operations.op.State)
}

func heldWhileReviving(
	d delivery,
	folderChange func(),
) {
	d.threads.revived = folderChange
}

func heldWhileDelivering(
	d delivery,
	folderChange func(),
) {
	d.threads.during = folderChange
}

func TestRetry_WithItsFolderChangingAtTheSameTimeStartsTheThreadOnce(t *testing.T) {
	tests := []startOrder{
		{name: "the folder change starts it first", hold: heldWhileReviving},
		{name: "the retry starts it first", hold: heldWhileDelivering},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func TestStart_AClosedOperationThatDidNotSucceedStartsNothing(t *testing.T) {
	states := []domainoperation.State{domainoperation.Cancelled, domainoperation.Lapsed}
	for _, state := range states {
		t.Run(string(state), func(t *testing.T) {
			d := newDelivery(t, 0)
			_, err := d.create.Create(t.Context(), createRequest(inFolder(gitFolder)))
			require.NoError(t, err)
			d.operations.op.State = state

			_, err = d.start.Run(t.Context(), input.Launch{Space: spaceID, Thread: threadID, Folder: gitFolder})

			require.ErrorIs(t, err, problem.ErrConflict)
			assert.Equal(t, "pending", d.threads.record.State)
			assert.Empty(t, d.threads.delivered)
		})
	}
}

func lapsed(
	d delivery,
) {
	d.operations.op.State = domainoperation.Lapsed
}

func broke(
	d delivery,
) {
	d.operations.op.State = domainoperation.Failed
}

type readyOperation struct {
	name    string
	folder  string
	stop    func(d delivery)
	deliver func(t *testing.T, d delivery)
}

func (c readyOperation) check(
	t *testing.T,
) {
	d := newDelivery(t, 0)
	d.threads.during = func() { c.stop(d) }
	_, err := d.create.Create(t.Context(), createRequest(inFolder(c.folder)))
	require.NoError(t, err)
	c.deliver(t, d)
	require.Equal(t, "ready", d.threads.record.State)
	require.NotEqual(t, domainoperation.Succeeded, d.operations.op.State)

	got, err := d.again(t)

	require.NoError(t, err)
	assert.Equal(t, "ready", got.State)
	assert.Equal(t, []string{"hello"}, d.threads.delivered)
	assert.Equal(t, domainoperation.Succeeded, d.operations.op.State)
}

func provisioned(
	t *testing.T,
	d delivery,
) {
	t.Helper()
	require.NoError(t, d.provision.Run(t.Context(), createRequest(inFolder(gitFolder))))
}

func TestRetry_AStartedThreadOnlyFinishesItsOperation(t *testing.T) {
	tests := []readyOperation{
		{name: "lapsed while delivering at once", folder: userDir, stop: lapsed, deliver: createAtOnce},
		{name: "failed while delivering at once", folder: userDir, stop: broke, deliver: createAtOnce},
		{name: "lapsed while delivering after provisioning", folder: gitFolder, stop: lapsed, deliver: provisioned},
		{name: "failed while delivering after provisioning", folder: gitFolder, stop: broke, deliver: provisioned},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

type declaredExtensions struct{}

func (declaredExtensions) DeclaresFooter(
	_ context.Context,
	extension domainextension.ID,
) (
	bool,
	error,
) {
	return extension == gitExt, nil
}

func (declaredExtensions) DeclaresSubmit(
	context.Context,
	domainextension.ID,
	string,
) (
	bool,
	error,
) {
	return false, nil
}

func problemNotFound() error {
	return problem.New(problem.NotFound, "thread: not found")
}
