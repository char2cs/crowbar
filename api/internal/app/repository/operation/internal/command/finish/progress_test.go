package finish_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestProgress(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d004"
	tests := []progressCase{
		{name: "adds an item", id: id, item: domainoperation.Item{ID: "c", Label: "C"}, wantItems: 3},
		{name: "replaces an item by id", id: id, item: domainoperation.Item{ID: "a", Label: "A", State: domainoperation.Succeeded}, wantItems: 2},
		{name: "refused once settled", id: id, item: domainoperation.Item{ID: "c"}, settled: true, wantCode: problem.Conflict, wantItems: 2},
		{name: "unknown operation", id: spy.OtherID, item: domainoperation.Item{ID: "c"}, wantCode: problem.NotFound, wantItems: 2},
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
	wantItems int
}

func (c progressCase) check(t *testing.T) {
	t.Parallel()

	const running = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d004"
	ops, db := spy.NewOps(t)
	clock := spy.NewClock()
	started := spy.MustStart(t, ops, clock, spy.TestSpec(running))
	if c.settled {
		_, err := dismiss.Cancel(context.Background(), ops, clock, running)
		require.NoError(t, err)
	}

	op, err := finish.Progress(context.Background(), ops, clock, c.id, c.item)

	assert.Equal(t, c.wantCode, spy.CodeOf(err))
	assert.Len(t, spy.MustFind(t, ops, running).Items, c.wantItems)
	if err != nil {
		return
	}
	assert.Len(t, op.Items, c.wantItems)
	assert.Equal(t, started.Version+1, op.Version)
	assert.True(t, op.Lease.Until.After(started.Lease.Until))
	assert.Len(t, spy.FactsOf(t, db), 2)
}
