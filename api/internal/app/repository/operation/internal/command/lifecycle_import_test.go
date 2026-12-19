package command

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func carriedFailure(
	id string,
) domainoperation.Operation {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	return domainoperation.Operation{
		ID:        id,
		Kind:      testKind,
		Label:     "Adding worktree",
		Space:     testSpace,
		State:     domainoperation.Failed,
		Items:     []domainoperation.Item{{ID: "a", Label: "A", State: domainoperation.Failed}},
		Error:     &problem.Problem{Code: problem.Internal, Message: "boom"},
		Version:   3,
		Attempt:   1,
		CreatedAt: at,
		UpdatedAt: at.Add(time.Minute),
	}
}

type importCase struct {
	name string
	op   domainoperation.Operation
	code problem.Code
}

func TestImport(t *testing.T) {
	open := carriedFailure(otherID)
	open.State = domainoperation.Running
	lapsed := carriedFailure(otherID)
	lapsed.State = domainoperation.Lapsed
	lapsed.Origin = origin.User()
	lapsed.Action = &domainoperation.Action{ID: "space.delete", Target: "s1"}
	unattributed := lapsed
	unattributed.Origin = origin.Origin{}
	actionless := lapsed
	actionless.Action = nil
	tests := []importCase{
		{"carries an unfinished delete as it was", lapsed, ""},
		{"refuses a lapsed operation not made by the user", unattributed, problem.InvalidArgument},
		{"refuses a lapsed operation without an action", actionless, problem.InvalidArgument},
		{"carries a failed operation as it was", carriedFailure(otherID), ""},
		{"refuses an operation without an id", carriedFailure(""), problem.InvalidArgument},
		{"refuses an id that is not a UUID", carriedFailure("not-a-uuid"), problem.InvalidArgument},
		{"refuses an operation still open", open, problem.InvalidArgument},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c importCase) check(t *testing.T) {
	t.Parallel()

	ops, db := newOps(t)

	err := Import(context.Background(), ops, c.op)

	assert.Equal(t, c.code, codeOf(err))
	if c.code != "" {
		assert.Empty(t, factsOf(t, db))
		return
	}
	assert.Equal(t, c.op, mustFind(t, ops, c.op.ID))
	assert.Len(t, factsOf(t, db), 1)
}

func TestImport_RunningTwiceKeepsTheFirstRow(t *testing.T) {
	t.Parallel()

	ops, db := newOps(t)
	first := carriedFailure(otherID)
	require.NoError(t, Import(context.Background(), ops, first))
	second := first
	second.Label = "Changed"

	require.NoError(t, Import(context.Background(), ops, second))

	assert.Equal(t, first, mustFind(t, ops, otherID))
	assert.Len(t, factsOf(t, db), 1)
}
