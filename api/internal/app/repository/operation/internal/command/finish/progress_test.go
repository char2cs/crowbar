package finish_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestProgress(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d004"
	tests := []progressCase{
		{name: "adds an item", id: id, item: domainoperation.Item{ID: "c", Label: "C"}, wantItems: 3},
		{name: "replaces an item by id", id: id, item: domainoperation.Item{ID: "a", Label: "A", State: domainoperation.Succeeded}, wantItems: 2},
		{name: "refused once settled", id: id, item: domainoperation.Item{ID: "c"}, settled: true, wantCode: problem.Conflict, wantText: "cannot progress while cancelled", wantItems: 2},
		{name: "unknown operation", id: OtherID, item: domainoperation.Item{ID: "c"}, wantCode: problem.NotFound, wantItems: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type progressCase struct {
	name      string
	id        string
	item      domainoperation.Item
	settled   bool
	wantCode  problem.Code
	wantText  string
	wantItems int
}

func (c progressCase) check(t *testing.T) {
	t.Parallel()

	const running = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d004"
	ops, db := NewOps(t)
	clock := NewClock()
	started := MustStart(t, ops, clock, SpecOf(running))
	if c.settled {
		_, err := dismiss.Cancel(context.Background(), ops, clock, running)
		require.NoError(t, err)
	}

	op, err := finish.Progress(context.Background(), ops, clock, c.id, c.item)

	assert.Equal(t, c.wantCode, CodeOf(err))
	if c.wantText != "" {
		require.ErrorContains(t, err, c.wantText)
	}
	assert.Len(t, MustFind(t, ops, running).Items, c.wantItems)
	if err != nil {
		return
	}
	assert.Len(t, op.Items, c.wantItems)
	assert.Equal(t, started.Version+1, op.Version)
	assert.True(t, op.Lease.Until.After(started.Lease.Until))
	assert.Len(t, FactsOf(t, db), 2)
}
