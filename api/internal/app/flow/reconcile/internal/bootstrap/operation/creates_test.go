package operation_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestBootOperationsSettlesThreadCreates(t *testing.T) {
	tests := []struct {
		name        string
		threads     map[string]agent.Thread
		wantCreated []agent.ThreadSpec
		wantFailed  map[string]string
	}{
		{
			name:    "a thread that exists is left to the agent recovery",
			threads: map[string]agent.Thread{"t1": {ID: "t1", State: "pending"}},
		},
		{
			name: "a missing thread is created from the intent as failed with Retry kept",
			wantCreated: []agent.ThreadSpec{{
				ID: "t1", SpaceID: spaceID, Folder: "wt", ParentThread: "p1", Prompt: "hi", PromptID: "first", ProviderID: "claude", Surface: "chat",
			}},
			wantFailed: map[string]string{"t1": "Crowbar restarted"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &bootOpFake{unfinished: []domainoperation.Operation{createOperation("t1")}, threads: tc.threads}

			require.NoError(t, settleBoot(t, fake))

			assert.Equal(t, tc.wantCreated, fake.created)
			assert.Equal(t, tc.wantFailed, fake.failedThrd)
			assert.Empty(t, fake.begun)
			assert.Equal(t, []string{"recover"}, fake.steps)
		})
	}
}

func TestBootOperationsFinishesTheCreateOfAStartedThread(t *testing.T) {
	tests := []struct {
		name         string
		state        domainoperation.State
		thread       string
		wantFinished []string
	}{
		{name: "lapsed by the restart", state: domainoperation.Lapsed, thread: "ready", wantFinished: []string{"t1"}},
		{name: "still running", state: domainoperation.Running, thread: "ready", wantFinished: []string{"t1"}},
		{name: "already failed keeps its failure", state: domainoperation.Failed, thread: "ready"},
		{name: "a pending thread is left", state: domainoperation.Lapsed, thread: "pending"},
		{name: "a failed thread keeps Retry", state: domainoperation.Lapsed, thread: "failed"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			create := createOperation("t1")
			create.State = tc.state
			fake := &bootOpFake{
				unfinished: []domainoperation.Operation{create},
				threads:    map[string]agent.Thread{"t1": {ID: "t1", State: tc.thread}},
			}

			require.NoError(t, settleBoot(t, fake))

			assert.Equal(t, tc.wantFinished, fake.finished)
			assert.Equal(t, tc.wantFinished, fake.begun)
		})
	}
}

func TestRegression_ACreateWhoseSetupWasDoneIsFinishedAtBoot(t *testing.T) {
	fake := &bootOpFake{
		unfinished: []domainoperation.Operation{createOperation("t1"), createOperation("t2")},
		threads:    map[string]agent.Thread{"t1": {ID: "t1", State: "pending"}, "t2": {ID: "t2", State: "pending"}},
		setUp:      map[string]bool{"t1": true},
	}

	require.NoError(t, fake.boot().Run(t.Context()))

	assert.Equal(t, []string{"t1"}, fake.finished)
	assert.Equal(t, []string{"t1"}, fake.begun)
	assert.Empty(t, fake.failedThrd)
}

func TestBootOperationsClosesACreateThatIsRefused(t *testing.T) {
	refusal := problem.New(problem.InvalidArgument, "no such permission level")
	tests := []struct {
		name        string
		mutate      func(op *domainoperation.Operation)
		createErr   error
		wantCreated []string
		wantReason  string
	}{
		{name: "by the engine", mutate: func(*domainoperation.Operation) {}, createErr: refusal, wantCreated: []string{"t1", "t2"}, wantReason: "no such permission level"},
		{
			name: "for want of an intent", mutate: func(op *domainoperation.Operation) { op.Action = nil },
			wantCreated: []string{"t2"}, wantReason: "the operation holds no intent",
		},
		{
			name: "for an intent nobody can read", mutate: func(op *domainoperation.Operation) { op.Action.Values = []byte(`{"provider":7}`) },
			wantCreated: []string{"t2"}, wantReason: "the operation holds an intent that cannot be read",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			first := createOperation("t1")
			tc.mutate(&first)
			fake := &bootOpFake{unfinished: []domainoperation.Operation{first, createOperation("t2")}, refusals: map[string]error{"t1": tc.createErr}}

			require.NoError(t, settleBoot(t, fake))

			assert.Contains(t, problem.Of(fake.rejected["t1"]).Message, tc.wantReason)
			assert.Len(t, fake.rejected, 1)
			assert.Equal(t, tc.wantCreated, fake.createdIDs())
			assert.Equal(t, map[string]string{"t2": "Crowbar restarted"}, fake.failedThrd)
		})
	}
}

func TestBootOperationsKeepsACreateWhoseOutcomeIsNotClear(t *testing.T) {
	broken := errors.New("disk I/O error")
	fake := &bootOpFake{unfinished: []domainoperation.Operation{createOperation("t1")}, createErr: errors.Join(problem.ErrNotFound, broken)}

	require.ErrorIs(t, settleBoot(t, fake), broken)

	assert.Empty(t, fake.rejected)
}
