package command_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fixedClock time.Time

func (c fixedClock) Now() time.Time {
	return time.Time(c)
}

func (fixedClock) After(
	_ time.Duration,
) <-chan time.Time {
	return nil
}

type importCase struct {
	name string
	runs int
}

func carriedFailure() domainoperation.Operation {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	return domainoperation.Operation{
		ID:        FirstID,
		Kind:      Kind,
		Label:     "Adding worktree",
		Space:     Space,
		State:     domainoperation.Failed,
		Items:     []domainoperation.Item{{ID: "a", Label: "A", State: domainoperation.Failed}},
		Error:     &problem.Problem{Code: problem.Internal, Message: "boom"},
		Attempt:   1,
		CreatedAt: at,
		UpdatedAt: at,
	}
}

func TestImporter_Import(t *testing.T) {
	tests := []importCase{
		{"a failed operation becomes readable", 1},
		{"a second run changes nothing", 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c importCase) check(t *testing.T) {
	ctx := context.Background()
	failed := carriedFailure()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	roles, err := operation.New(ctx, db, fixedClock(failed.CreatedAt), noAnswers{}, func(error) {})
	require.NoError(t, err)
	importer, reader := roles.Importer, roles.Reader

	for range c.runs {
		require.NoError(t, importer.Import(ctx, failed))
	}

	got, err := reader.Get(ctx, FirstID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, failed, *got)
	all, err := reader.Snapshot(ctx)
	require.NoError(t, err)
	assert.Len(t, all, 1)
}
