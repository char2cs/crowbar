package creation_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/creation"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestCreate_WritesTheOperationBeforeTheThread(t *testing.T) {
	r := newRig(t)
	entry := request.Footer{Ext: gitExt, Submit: submitID, Values: json.RawMessage(`{"branch":"x"}`)}
	req := createRequest(func(req *request.Request) {
		req.Folder = gitFolder
		req.ParentThread = "parent-1"
		req.Footer = []request.Footer{entry}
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
	first, err := r.flow.Create(t.Context(), createRequest(func(req *request.Request) { req.Folder = gitFolder }))
	require.NoError(t, err)

	again, err := r.flow.Create(t.Context(), createRequest(func(req *request.Request) { req.Folder = gitFolder }))

	require.NoError(t, err)
	assert.Equal(t, first, again)
	assert.Len(t, r.operations.started, 1)
	assert.Len(t, r.threads.created, 1)
}

func TestCreate_AnotherFirstMessageUnderAKnownThreadIsRefused(t *testing.T) {
	r := newRig(t)
	named := func(promptID string) request.Request {
		return createRequest(func(req *request.Request) { req.Folder, req.PromptID = gitFolder, promptID })
	}
	_, err := r.flow.Create(t.Context(), named("first"))
	require.NoError(t, err)

	_, repeated := r.flow.Create(t.Context(), named("first"))
	_, other := r.flow.Create(t.Context(), named("second"))

	require.NoError(t, repeated)
	require.ErrorIs(t, other, agent.ErrRequestIDInUse)
	assert.Equal(t, "first", r.threads.created[0].PromptID)
}

func TestCreate_StartsAtOnceWithoutAnOwnerFooter(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*request.Request)
	}{
		{"user folder", nil},
		{"space level", func(req *request.Request) { req.Folder = "" }},
		{"bare terminal in a footer owner's folder", func(req *request.Request) {
			req.Folder = gitFolder
			req.Surface = agent.SurfaceTerminal
			req.Prompt = ""
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)

			got, err := r.flow.Create(t.Context(), createRequest(tc.mutate))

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
		mutate func(*request.Request)
	}{
		{"owner declares a footer", func(req *request.Request) { req.Folder = gitFolder }},
		{"terminal with a prompt in a footer owner's folder", func(req *request.Request) {
			req.Folder = gitFolder
			req.Surface = agent.SurfaceTerminal
		}},
		{"entries from the shell", func(req *request.Request) {
			req.Footer = []request.Footer{{Ext: gitExt, Submit: submitID}}
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)

			got, err := r.flow.Create(t.Context(), createRequest(tc.mutate))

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
		entry request.Footer
	}{
		{"unknown submit", request.Footer{Ext: gitExt, Submit: "git.other"}},
		{"unknown extension", request.Footer{Ext: "ghost", Submit: submitID}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)

			_, err := r.flow.Create(t.Context(), createRequest(withFooter(tc.entry)))

			require.ErrorIs(t, err, creation.ErrUndeclaredSubmit)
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

			_, err := r.flow.Create(t.Context(), createRequest(nil))

			require.ErrorIs(t, err, errStore)
			assert.Equal(t, tc.wantOrder, *r.order)
			assert.Empty(t, r.threads.records)
		})
	}
}

func TestCreate_OperationWithoutThreadIsRetriedByTheSameID(t *testing.T) {
	r := newRig(t)
	r.operations.failOn = "start"
	_, err := r.flow.Create(t.Context(), createRequest(nil))
	require.ErrorIs(t, err, errStore)
	r.operations.failOn = ""

	got, err := r.flow.Create(t.Context(), createRequest(nil))

	require.NoError(t, err)
	assert.Equal(t, threadID, got.ID)
	assert.Len(t, r.threads.created, 1)
}

func TestCreate_OperationWrittenButThreadMissingIsRetriedByTheSameID(t *testing.T) {
	r := newRig(t)
	r.threads.failOn = "create"

	_, err := r.flow.Create(t.Context(), createRequest(nil))

	require.ErrorIs(t, err, errStore)
	assert.Equal(t, []string{"operation.start", "thread.create"}, *r.order)
	assert.NotNil(t, r.operations.started[0].Intent)
	assert.Empty(t, r.operations.rejected, "nobody knows yet whether the thread was written")
	assert.Empty(t, r.threads.records)

	r.threads.failOn = ""
	got, err := r.flow.Create(t.Context(), createRequest(nil))

	require.NoError(t, err)
	assert.Equal(t, threadID, got.ID)
	assert.Contains(t, r.threads.records, threadID)
}

func TestCreate_ARefusedThreadClosesTheOperation(t *testing.T) {
	tests := []struct {
		name    string
		failOn  string
		wantErr error
	}{
		{name: "with its reason"},
		{name: "already closed by another caller", failOn: "settled"},
		{name: "a close that fails is told", failOn: "reject", wantErr: errStore},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)
			r.threads.failOn, r.operations.failOn = "refuse", tc.failOn

			_, err := r.flow.Create(t.Context(), createRequest(nil))

			require.ErrorIs(t, err, errRefused)
			assert.Equal(t, tc.wantErr != nil, errors.Is(err, errStore))
			assert.Equal(t, []error{errRefused}, r.operations.rejected)
			assert.Empty(t, r.failer.causes)
		})
	}
}

func TestCreate_AnUndeliveredPromptAnswersTheFailedThreadAndKeepsTheOperationOpen(t *testing.T) {
	r := newRig(t)
	r.threads.failOn = "deliver"

	got, err := r.flow.Create(t.Context(), createRequest(nil))
	require.NoError(t, err)
	again, err := r.flow.Create(t.Context(), createRequest(nil))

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

	_, err := r.flow.Create(t.Context(), createRequest(nil))

	require.ErrorIs(t, err, errStore)
	require.ErrorIs(t, err, errNeedsApproval)
}

func TestCreate_AFailedImmediateStartFailsTheOperationOnce(t *testing.T) {
	tests := []failedImmediate{
		{name: "start", threads: "start"},
		{name: "finish", operations: "finish"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type failedImmediate struct {
	name       string
	threads    string
	operations string
}

func (c failedImmediate) check(t *testing.T) {
	r := newRig(t)
	r.threads.failOn = c.threads
	r.operations.failOn = c.operations

	_, err := r.flow.Create(t.Context(), createRequest(nil))

	require.ErrorIs(t, err, errStore)
	require.Len(t, r.failer.causes, 1)
	require.ErrorIs(t, r.failer.causes[0], errStore)
}

func TestCreate_AnOperationSettledByARacingStartIsNotAFailure(t *testing.T) {
	r := newRig(t)
	r.operations.failOn = "settled"

	got, err := r.flow.Create(t.Context(), createRequest(nil))

	require.NoError(t, err)
	assert.Equal(t, "ready", got.State)
	assert.Empty(t, r.failer.causes)
}

func TestCreate_AThreadStartedByAnotherCallerIsLeftToIt(t *testing.T) {
	r := newRig(t)
	r.threads.failOn = "started"

	got, err := r.flow.Create(t.Context(), createRequest(nil))

	require.NoError(t, err)
	assert.Equal(t, "ready", got.State)
	assert.Empty(t, r.operations.finished)
	assert.Empty(t, r.failer.causes)
}

var errNeedsApproval = problem.New(problem.Conflict, "needs approval")
