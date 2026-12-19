package agent_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	operationagent "github.com/char2cs/crowbar/api/internal/app/repository/operation/agent"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/probe"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var (
	_ agentport.Operations       = operationagent.Operations(nil)
	_ agentport.ParkedOperations = operationagent.Operations(nil)
)

func newClock() probe.StepClock {
	at := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	return probe.NewStepClock(&at)
}

func TestAgentOperationsOpenCreates(t *testing.T) {
	t.Parallel()

	tests := []openCreatesCase{
		{name: "an open thread.create is listed", kind: domainoperation.ThreadCreate, want: []string{probe.FirstID}},
		{name: "another kind is not", kind: probe.Kind},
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
	repo, db := probe.NewRepo(t)
	agent, err := operationagent.New(ctx, db, newClock())
	require.NoError(t, err)
	started := probe.Spec(probe.FirstID, "folder-1")
	started.Kind = c.kind
	_, err = repo.Start(ctx, started)
	require.NoError(t, err)
	if c.settled {
		_, err = repo.Finish(ctx, probe.FirstID)
		require.NoError(t, err)
	}

	got, err := agent.OpenCreates(ctx)

	require.NoError(t, err)
	assert.Equal(t, c.want, got)
}

func TestNewAgentOperationsRefusesClosedDatabase(t *testing.T) {
	t.Parallel()

	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	sql, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sql.Close())

	_, err = operationagent.New(context.Background(), db, newClock())

	require.Error(t, err)
}

func TestAgentOperationsFailRecordsAFailedOperationOnTheThread(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, db := probe.NewRepo(t)
	agent, err := operationagent.New(ctx, db, newClock())
	require.NoError(t, err)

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
	repo, db := probe.NewRepo(t)
	agent, err := operationagent.New(ctx, db, newClock())
	require.NoError(t, err)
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
