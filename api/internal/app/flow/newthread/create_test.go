package newthread_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestCreate_WritesTheOperationBeforeTheThread(t *testing.T) {
	r := newRig(t)
	entry := newthread.CreateFooter{Ext: gitExt, Submit: submitID, Values: json.RawMessage(`{"branch":"x"}`)}
	req := request(func(req *newthread.CreateRequest) {
		req.Folder = gitFolder
		req.ParentThread = "parent-1"
		req.Footer = []newthread.CreateFooter{entry}
	})

	got, err := r.flow.Create(t.Context(), req)

	require.NoError(t, err)
	assert.Equal(t, "pending", got.State)
	assert.Equal(t, []string{"operation.start", "thread.create"}, *r.order)
	assert.Equal(t, domainoperation.ThreadCreate, r.operations.started[0].Kind)
	assert.Equal(t, threadID, r.operations.started[0].ID)
	assert.Equal(t, fact.Subject{Space: spaceID, Folder: gitFolder, Thread: threadID}, r.operations.started[0].Subject)
	stored := *r.operations.started[0].Intent
	assert.True(t, stored.Origin.IsUser())
	assert.JSONEq(
		t,
		`{"folder":"repo","parentThreadId":"parent-1","prompt":"hello","surface":"chat","footer":[{"ext":"git","submit":"git.new-thread","values":{"branch":"x"}}]}`,
		string(stored.Action.Values),
	)
	assert.Equal(t, agent.ThreadSpec{
		ID: threadID, SpaceID: spaceID, Folder: gitFolder, ParentThread: "parent-1", Prompt: "hello", Surface: agent.SurfaceChat,
	}, r.threads.created[0])
	assert.Empty(t, r.threads.started)
}

func TestCreate_RepeatReturnsTheExistingThread(t *testing.T) {
	r := newRig(t)
	first, err := r.flow.Create(t.Context(), request(func(req *newthread.CreateRequest) { req.Folder = gitFolder }))
	require.NoError(t, err)

	again, err := r.flow.Create(t.Context(), request(func(req *newthread.CreateRequest) { req.Folder = gitFolder }))

	require.NoError(t, err)
	assert.Equal(t, first, again)
	assert.Len(t, r.operations.started, 1)
	assert.Len(t, r.threads.created, 1)
}

func TestCreate_StartsAtOnceWithoutAnOwnerFooter(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*newthread.CreateRequest)
	}{
		{"user folder", nil},
		{"space level", func(req *newthread.CreateRequest) { req.Folder = "" }},
		{"bare terminal in a footer owner's folder", func(req *newthread.CreateRequest) {
			req.Folder = gitFolder
			req.Surface = agent.SurfaceTerminal
			req.Prompt = ""
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)

			got, err := r.flow.Create(t.Context(), request(tc.mutate))

			require.NoError(t, err)
			assert.Equal(t, "ready", got.State)
			assert.Equal(t, []string{threadID}, r.threads.started)
			assert.Equal(t, []string{threadID}, r.operations.finished)
		})
	}
}

func TestCreate_StaysPendingForFooterWork(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*newthread.CreateRequest)
	}{
		{"owner declares a footer", func(req *newthread.CreateRequest) { req.Folder = gitFolder }},
		{"terminal with a prompt in a footer owner's folder", func(req *newthread.CreateRequest) {
			req.Folder = gitFolder
			req.Surface = agent.SurfaceTerminal
		}},
		{"entries from the shell", func(req *newthread.CreateRequest) {
			req.Footer = []newthread.CreateFooter{{Ext: gitExt, Submit: submitID}}
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)

			got, err := r.flow.Create(t.Context(), request(tc.mutate))

			require.NoError(t, err)
			assert.Equal(t, "pending", got.State)
			assert.Empty(t, r.threads.started)
			assert.Empty(t, r.operations.finished)
		})
	}
}

func TestCreate_RefusesAnUndeclaredSubmit(t *testing.T) {
	tests := []struct {
		name  string
		entry newthread.CreateFooter
	}{
		{"unknown submit", newthread.CreateFooter{Ext: gitExt, Submit: "git.other"}},
		{"unknown extension", newthread.CreateFooter{Ext: "ghost", Submit: submitID}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)

			_, err := r.flow.Create(t.Context(), request(withFooter(tc.entry)))

			require.ErrorIs(t, err, newthread.ErrUndeclaredSubmit)
			assert.Empty(t, *r.order)
		})
	}
}

func TestCreate_AFailedWriteLeavesNoThread(t *testing.T) {
	tests := []struct {
		name      string
		failOn    string
		wantOrder []string
	}{
		{"operation start", "start", []string{"operation.start"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)
			r.operations.failOn = tc.failOn

			_, err := r.flow.Create(t.Context(), request(nil))

			require.ErrorIs(t, err, errStore)
			assert.Equal(t, tc.wantOrder, *r.order)
			assert.Empty(t, r.threads.records)
		})
	}
}

func TestCreate_OperationWithoutThreadIsRetriedByTheSameID(t *testing.T) {
	r := newRig(t)
	r.operations.failOn = "start"
	_, err := r.flow.Create(t.Context(), request(nil))
	require.ErrorIs(t, err, errStore)
	r.operations.failOn = ""

	got, err := r.flow.Create(t.Context(), request(nil))

	require.NoError(t, err)
	assert.Equal(t, threadID, got.ID)
	assert.Len(t, r.threads.created, 1)
}

func TestCreate_OperationWrittenButThreadMissingIsRetriedByTheSameID(t *testing.T) {
	r := newRig(t)
	r.threads.failOn = "create"

	_, err := r.flow.Create(t.Context(), request(nil))

	require.ErrorIs(t, err, errStore)
	assert.Equal(t, []string{"operation.start", "thread.create"}, *r.order)
	assert.NotNil(t, r.operations.started[0].Intent)
	assert.Empty(t, r.threads.records)

	r.threads.failOn = ""
	got, err := r.flow.Create(t.Context(), request(nil))

	require.NoError(t, err)
	assert.Equal(t, threadID, got.ID)
	assert.Contains(t, r.threads.records, threadID)
}

func TestCreate_AnUndeliveredPromptAnswersTheFailedThreadAndKeepsTheOperationOpen(t *testing.T) {
	r := newRig(t)
	r.threads.failOn = "deliver"

	got, err := r.flow.Create(t.Context(), request(nil))
	require.NoError(t, err)
	again, err := r.flow.Create(t.Context(), request(nil))

	require.NoError(t, err)
	assert.Equal(t, "failed", got.State)
	assert.NotEmpty(t, got.Reason)
	assert.Equal(t, got, again)
	assert.Len(t, r.threads.created, 1)
	assert.Len(t, r.operations.started, 1)
	assert.Empty(t, r.operations.finished)
	require.Len(t, r.failer.causes, 1)
	require.ErrorIs(t, r.failer.causes[0], errStore)
}

func TestCreate_AFailedThreadThatCannotBeRecordedIsAnError(t *testing.T) {
	r := newRig(t)
	r.threads.failOn = "deliver"
	r.failer.err = errNeedsApproval

	_, err := r.flow.Create(t.Context(), request(nil))

	require.ErrorIs(t, err, errStore)
	require.ErrorIs(t, err, errNeedsApproval)
}

var errUndeliverable = problem.New(problem.FailedDependency, "provider process exited during startup")

type engineThreads struct {
	record    agent.Thread
	delivered []string
	refusals  int
	during    func()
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
	create     *newthread.Newthread
	start      *newthread.Start
	retry      *newthread.Retry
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
	folders := fakeFolders{tree: tree}
	extensions := &fakeExtensions{footers: map[domainextension.ID]bool{gitExt: true}}
	fail := newthread.NewFail(threads, operations)
	start := newthread.NewStart(folders, operations, operations, operations, threads, fail)
	unused := &retryRig{}
	driver := newthread.NewRetryDriver(operations, operations, folders, unused, unused, unused)
	return delivery{
		threads:    threads,
		operations: operations,
		create:     newthread.New(threads, threads, operations, operations, folders, extensions, fail),
		start:      start,
		retry:      newthread.NewRetry(operations, operations, threads, threads, driver, start, fail),
	}
}

func (d delivery) again(
	t *testing.T,
) (
	agent.Thread,
	error,
) {
	t.Helper()
	return d.retry.Run(t.Context(), newthread.RetryInput{Thread: threadID})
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
			_, err := d.create.Create(t.Context(), request(func(req *newthread.CreateRequest) { req.Folder = tc.folder }))
			require.NoError(t, err)
			tc.deliver(t, d)
			d.requireBothFailed(t)
			require.NoError(t, d.start.Heard(t.Context(), event.Fact{Name: event.FolderChanged, Space: spaceID, Target: gitFolder}))
			d.requireBothFailed(t)

			for range tc.refusals - 1 {
				_, err = d.again(t)
				require.ErrorIs(t, err, errUndeliverable)
				d.requireBothFailed(t)
			}
			d.threads.during = func() {
				second, err := d.again(t)
				require.NoError(t, err)
				assert.Equal(t, threadID, second.ID)
			}
			got, err := d.again(t)

			require.NoError(t, err)
			assert.Equal(t, "ready", got.State)
			assert.Equal(t, []string{"hello"}, d.threads.delivered)
			assert.Equal(t, domainoperation.Succeeded, d.operations.op.State)
		})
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
	_, err := d.start.Run(t.Context(), newthread.StartInput{Space: spaceID, Thread: threadID, Folder: gitFolder})
	require.ErrorIs(t, err, errUndeliverable)
}
