package command

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestLapseAllHeld(t *testing.T) {
	t.Parallel()

	const (
		first   = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d401"
		second  = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d402"
		settled = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d403"
	)
	ops, db := newOps(t)
	clock := newClock()
	mustStart(t, ops, clock, testSpec(first))
	elsewhere := testSpec(second)
	elsewhere.Subject.Folder = "folder-2"
	mustStart(t, ops, clock, elsewhere)
	done := testSpec(settled)
	done.Subject.Folder = "folder-3"
	mustStart(t, ops, clock, done)
	_, err := Cancel(context.Background(), ops, clock, settled)
	require.NoError(t, err)

	require.NoError(t, LapseAllHeld(context.Background(), ops, clock, "Crowbar restarted"))

	assert.Equal(t, domainoperation.Lapsed, mustFind(t, ops, first).State)
	assert.Equal(t, domainoperation.Lapsed, mustFind(t, ops, second).State)
	assert.Equal(t, domainoperation.Cancelled, mustFind(t, ops, settled).State)
	assert.Equal(t, 2, countNamed(factsOf(t, db), event.OperationLapsed))
}

func countNamed(
	facts []changedFact,
	name event.Name,
) (
	count int,
) {
	for _, fact := range facts {
		if fact.Name == name {
			count++
		}
	}
	return count
}
