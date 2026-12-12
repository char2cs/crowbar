package operation_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var _ agentport.Operations = (*operation.AgentOperations)(nil)

func TestAgentOperationsOpenCreates(t *testing.T) {
	t.Parallel()

	tests := []openCreatesCase{
		{name: "an open thread.create is listed", kind: domainoperation.ThreadCreate, want: []string{firstID}},
		{name: "another kind is not", kind: kind},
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
	repo, db := newRepo(t)
	agent, err := operation.NewAgentOperations(ctx, db)
	require.NoError(t, err)
	started := spec(firstID, "folder-1")
	started.Kind = c.kind
	_, err = repo.Start(ctx, started)
	require.NoError(t, err)
	if c.settled {
		_, err = repo.Finish(ctx, firstID)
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

	_, err = operation.NewAgentOperations(context.Background(), db)

	require.Error(t, err)
}
