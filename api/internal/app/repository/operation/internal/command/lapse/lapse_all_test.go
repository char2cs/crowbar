package lapse_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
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
	ops, db := spy.NewOps(t)
	clock := spy.NewClock()
	spy.MustStart(t, ops, clock, spy.TestSpec(first))
	elsewhere := spy.TestSpec(second)
	elsewhere.Subject.Folder = "folder-2"
	spy.MustStart(t, ops, clock, elsewhere)
	done := spy.TestSpec(settled)
	done.Subject.Folder = "folder-3"
	spy.MustStart(t, ops, clock, done)
	_, err := dismiss.Cancel(context.Background(), ops, clock, settled)
	require.NoError(t, err)

	require.NoError(t, lapse.LapseAllHeld(context.Background(), ops, clock, "Crowbar restarted"))

	assert.Equal(t, domainoperation.Lapsed, spy.MustFind(t, ops, first).State)
	assert.Equal(t, domainoperation.Lapsed, spy.MustFind(t, ops, second).State)
	assert.Equal(t, domainoperation.Cancelled, spy.MustFind(t, ops, settled).State)
	assert.Equal(t, 2, spy.CountNamed(spy.FactsOf(t, db), event.OperationLapsed))
}
