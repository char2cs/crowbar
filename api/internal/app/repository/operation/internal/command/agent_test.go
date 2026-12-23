package command_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/thread"
)

var (
	_ thread.Operations = (*command.Agent)(nil)
	_ thread.Parked     = (*command.Agent)(nil)
)

func TestAgentOperationsOpenCreates(t *testing.T) {
	t.Parallel()

	tests := []openCreatesCase{
		{name: "an open thread.create is listed", kind: domainoperation.ThreadCreate, want: []string{FirstID}},
		{name: "another kind is not", kind: Kind},
		{name: "a settled thread.create is not", kind: domainoperation.ThreadCreate, settled: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type openCreatesCase struct {
	name    string
	kind    domainoperation.Kind
	settled bool
	want    []string
}

func (c openCreatesCase) check(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, _ := NewRepo(t)
	agent := repo.Roles.Agent
	started := Spec(FirstID, "folder-1")
	started.Kind = c.kind
	_, err := repo.Start(ctx, started)
	require.NoError(t, err)
	if c.settled {
		_, err = repo.Finish(ctx, FirstID)
		require.NoError(t, err)
	}

	got, err := agent.OpenCreates(ctx)

	require.NoError(t, err)
	assert.Equal(t, c.want, got)
}

func TestAgentOperationsFailRecordsAFailedOperationOnTheThread(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, _ := NewRepo(t)
	agent := repo.Roles.Agent

	require.NoError(t, agent.Fail(ctx, "thread.save", "Save chat", "t1", errors.New("read model down")))

	all, err := repo.Snapshot(ctx)
	require.NoError(t, err)
	require.Len(t, all, 1)
	assert.Equal(t, domainoperation.Kind("thread.save"), all[0].Kind)
	assert.Equal(t, "Save chat", all[0].Label)
	assert.Equal(t, domainthread.ID("t1"), all[0].Thread)
	assert.Equal(t, domainoperation.Failed, all[0].State)
	assert.False(t, all[0].Dismissed)
}

func TestAgentOperationsDismissHidesTheFailedOperationOfTheThread(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, _ := NewRepo(t)
	agent := repo.Roles.Agent
	require.NoError(t, agent.Fail(ctx, "thread.save", "Save chat", "t1", errors.New("down")))
	require.NoError(t, agent.Fail(ctx, "thread.save", "Save chat", "t2", errors.New("down")))

	require.NoError(t, agent.Dismiss(ctx, "thread.save", "t1"))

	all, err := repo.Snapshot(ctx)
	require.NoError(t, err)
	dismissed := map[domainthread.ID]bool{}
	for _, op := range all {
		dismissed[op.Thread] = op.Dismissed
	}
	assert.Equal(t, map[domainthread.ID]bool{"t1": true, "t2": false}, dismissed)
}

func TestAgentOperationsFailingListsTheThreadsWithAnUndismissedFailure(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, _ := NewRepo(t)
	agent := repo.Roles.Agent
	require.NoError(t, agent.Fail(ctx, "thread.save", "Save chat", "t1", errors.New("down")))
	require.NoError(t, agent.Fail(ctx, "thread.save", "Save chat", "t2", errors.New("down")))
	require.NoError(t, agent.Fail(ctx, "git.merge", "Merge", "t3", errors.New("down")))
	require.NoError(t, agent.Dismiss(ctx, "thread.save", "t1"))

	failing, err := agent.Failing(ctx, "thread.save")

	require.NoError(t, err)
	assert.Equal(t, []domainthread.ID{"t2"}, failing)
}
