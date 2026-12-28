package start_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/start"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestStart(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d001"
	otherKind := SpecOf(OtherID)
	otherKind.Kind = "git.merge"
	otherFolder := SpecOf(OtherID)
	otherFolder.Subject.Folder = "folder-2"
	tests := []startCase{
		{name: "new operation runs with a lease", spec: SpecOf(id), wantFacts: 1},
		{name: "empty id gets one", spec: SpecOf(""), wantFacts: 1},
		{name: "same id and work replays", given: []fact.Spec{SpecOf(id)}, spec: SpecOf(id), wantFacts: 1},
		{name: "same id other kind conflicts", given: []fact.Spec{SpecOf(id)}, spec: WithID(otherKind, id), wantCode: problem.OperationIDConflict, wantFacts: 1},
		{name: "same id other subject conflicts", given: []fact.Spec{SpecOf(id)}, spec: WithID(otherFolder, id), wantCode: problem.OperationIDConflict, wantFacts: 1},
		{name: "malformed id is invalid", spec: SpecOf("not-a-uuid"), wantCode: problem.InvalidArgument},
		{name: "same kind and subject while open is refused", given: []fact.Spec{SpecOf(id)}, spec: SpecOf(OtherID), wantCode: problem.OperationRunning, wantFacts: 1},
		{name: "other subject runs beside it", given: []fact.Spec{SpecOf(id)}, spec: otherFolder, wantFacts: 2},
		{name: "other kind runs beside it", given: []fact.Spec{SpecOf(id)}, spec: otherKind, wantFacts: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type startCase struct {
	name      string
	given     []fact.Spec
	spec      fact.Spec
	wantCode  problem.Code
	wantFacts int
}

func (c startCase) check(t *testing.T) {
	t.Parallel()

	ops, db := NewOps(t)
	clock := NewClock()
	for _, spec := range c.given {
		MustStart(t, ops, clock, spec)
	}

	op, err := start.Start(context.Background(), ops, clock, c.spec)

	assert.Equal(t, c.wantCode, CodeOf(err))
	assert.Len(t, FactsOf(t, db), c.wantFacts)
	if err != nil {
		return
	}
	assert.Equal(t, domainoperation.Running, op.State)
	assert.Equal(t, 1, op.Attempt)
	assert.Equal(t, c.spec.Subject.Folder, op.Folder)
	assert.False(t, op.Lease.Until.IsZero())
	assert.Equal(t, op, MustFind(t, ops, op.ID))
}

func TestStartAfterSettledReplaysTheRecord(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d002"
	ops, _ := NewOps(t)
	clock := NewClock()
	MustStart(t, ops, clock, SpecOf(id))
	finished, err := finish.Fail(context.Background(), ops, clock, id, problem.New(problem.Conflict, "x"))
	require.NoError(t, err)

	replayed, err := start.Start(context.Background(), ops, clock, SpecOf(id))

	require.NoError(t, err)
	assert.Equal(t, finished, replayed)
	_, err = start.Start(context.Background(), ops, clock, SpecOf(OtherID))
	require.NoError(t, err)
}

func TestStartAfterARejectionBeginsAgain(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d004"
	ops, _ := NewOps(t)
	clock := NewClock()
	MustStart(t, ops, clock, SpecOf(id))
	rejected, err := dismiss.Reject(context.Background(), ops, clock, id, problem.New(problem.InvalidArgument, "x"))
	require.NoError(t, err)
	corrected := SpecOf(id)
	corrected.Subject.Folder = "elsewhere"

	again, err := start.Start(context.Background(), ops, clock, corrected)

	require.NoError(t, err)
	assert.Equal(t, domainoperation.Running, again.State)
	assert.Equal(t, 1, again.Attempt)
	assert.Nil(t, again.Error)
	assert.Equal(t, "elsewhere", again.Folder)
	assert.Greater(t, again.Version, rejected.Version)
	assert.Equal(t, again, MustFind(t, ops, id))
}

func TestStartWithAnIntentStoresItInTheSameWrite(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d003"
	ops, db := NewOps(t)
	spec := SpecOf(id)
	spec.Intent = &fact.Intent{
		Origin:        event.UserOrigin(),
		Action:        &call.Action{ID: "thread.create", Target: id, Values: []byte(`{"prompt":"hi"}`)},
		Consent:       consent.DiscardWorkAtRisk,
		ResumeConsent: consent.DiscardWorkAtRisk,
	}

	op, err := start.Start(context.Background(), ops, NewClock(), spec)

	require.NoError(t, err)
	assert.Len(t, FactsOf(t, db), 1)
	found := MustFind(t, ops, id)
	assert.Equal(t, op, found)
	assert.True(t, found.Origin.IsUser())
	assert.Equal(t, spec.Intent.Action, found.Action)
	assert.Equal(t, consent.DiscardWorkAtRisk, found.Consent)
	assert.Equal(t, consent.DiscardWorkAtRisk, found.ResumeConsent)
}
