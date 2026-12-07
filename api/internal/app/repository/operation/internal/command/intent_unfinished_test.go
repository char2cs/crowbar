package command

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	runningID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d210"
	lapsedID  = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d211"
	failedID  = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d212"
	doneID    = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d213"
	createID  = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d214"
	lapsedNew = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d215"
)

func seeded(
	t *testing.T,
) (
	ops store.Operations,
	clock Clock,
) {
	t.Helper()
	ctx := context.Background()
	ops, _ = newOps(t)
	clock = newClock()
	for i, id := range []string{runningID, lapsedID, failedID, doneID, createID, lapsedNew} {
		spec := testSpec(id)
		spec.Subject.Folder = "folder-" + string(rune('a'+i))
		spec.Subject.Thread = "thread-1"
		if id == createID || id == lapsedNew {
			spec.Kind = domainoperation.ThreadCreate
		}
		mustStart(t, ops, clock, spec)
	}
	_, err := Lapse(ctx, ops, clock, lapsedID, "Crowbar restarted")
	require.NoError(t, err)
	_, err = Fail(ctx, ops, clock, failedID, problem.New(problem.Conflict, "boom"))
	require.NoError(t, err)
	_, err = Finish(ctx, ops, clock, doneID)
	require.NoError(t, err)
	_, err = Fail(ctx, ops, clock, createID, problem.New(problem.Conflict, "boom"))
	require.NoError(t, err)
	return ops, clock
}

func idsOf(
	ops []domainoperation.Operation,
) (
	ids []string,
) {
	ids = make([]string, 0, len(ops))
	for _, op := range ops {
		ids = append(ids, op.ID)
	}
	slices.Sort(ids)
	return ids
}

func TestUnfinished(t *testing.T) {
	t.Parallel()

	ops, _ := seeded(t)

	got, err := Unfinished(context.Background(), ops)

	require.NoError(t, err)
	assert.Equal(t, []string{runningID, lapsedID, createID, lapsedNew}, idsOf(got))
}
