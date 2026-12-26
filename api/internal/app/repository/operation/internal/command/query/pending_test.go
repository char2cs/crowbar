package query_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/query"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

var _ reconcile.ThreadOperations = (*query.Pending)(nil)

func TestPending_OpenOfThreadReadsOnlyTheOpenOperationsOfThatThread(t *testing.T) {
	t.Parallel()

	const (
		mineID    = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d601"
		settledID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d602"
		otherID   = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d603"
	)
	ctx := context.Background()
	ops, _ := NewOps(t)
	clock := NewClock()
	for id, thread := range map[string]string{mineID: "thread-1", settledID: "thread-1", otherID: "thread-2"} {
		spec := SpecOf(id)
		spec.Subject = fact.Subject{Space: TestSpace, Folder: "folder-" + id, Thread: domainthread.ID(thread)}
		MustStart(t, ops, clock, spec)
	}
	_, err := finish.Finish(ctx, ops, clock, settledID)
	require.NoError(t, err)

	open, err := query.NewPending(ops).OpenOfThread(ctx, "thread-1")

	require.NoError(t, err)
	require.Len(t, open, 1)
	assert.Equal(t, mineID, open[0].ID)
}
