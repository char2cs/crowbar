package command

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestStart(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d001"
	otherKind := testSpec(otherID)
	otherKind.Kind = "git.merge"
	otherFolder := testSpec(otherID)
	otherFolder.Subject.Folder = "folder-2"
	tests := []startCase{
		{name: "new operation runs with a lease", spec: testSpec(id), wantFacts: 1},
		{name: "empty id gets one", spec: testSpec(""), wantFacts: 1},
		{name: "same id and work replays", given: []Spec{testSpec(id)}, spec: testSpec(id), wantFacts: 1},
		{name: "same id other kind conflicts", given: []Spec{testSpec(id)}, spec: withID(otherKind, id), wantCode: problem.OperationIDConflict, wantFacts: 1},
		{name: "same id other subject conflicts", given: []Spec{testSpec(id)}, spec: withID(otherFolder, id), wantCode: problem.OperationIDConflict, wantFacts: 1},
		{name: "malformed id is invalid", spec: testSpec("not-a-uuid"), wantCode: problem.InvalidArgument},
		{name: "same kind and subject while open is refused", given: []Spec{testSpec(id)}, spec: testSpec(otherID), wantCode: problem.OperationRunning, wantFacts: 1},
		{name: "other subject runs beside it", given: []Spec{testSpec(id)}, spec: otherFolder, wantFacts: 2},
		{name: "other kind runs beside it", given: []Spec{testSpec(id)}, spec: otherKind, wantFacts: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type startCase struct {
	name      string
	given     []Spec
	spec      Spec
	wantCode  problem.Code
	wantFacts int
}

func (c startCase) check(t *testing.T) {
	t.Parallel()

	ops, db := newOps(t)
	clock := newClock()
	for _, spec := range c.given {
		mustStart(t, ops, clock, spec)
	}

	op, err := Start(context.Background(), ops, clock, c.spec)

	assert.Equal(t, c.wantCode, codeOf(err))
	assert.Len(t, factsOf(t, db), c.wantFacts)
	if err != nil {
		return
	}
	assert.Equal(t, domainoperation.Running, op.State)
	assert.Equal(t, 1, op.Attempt)
	assert.Equal(t, c.spec.Subject.Folder, op.Folder)
	assert.False(t, op.Lease.Until.IsZero())
	assert.Equal(t, op, mustFind(t, ops, op.ID))
}

func TestStartAfterSettledReplaysTheRecord(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d002"
	ops, _ := newOps(t)
	clock := newClock()
	mustStart(t, ops, clock, testSpec(id))
	finished, err := Fail(context.Background(), ops, clock, id, problem.New(problem.Conflict, "x"))
	require.NoError(t, err)

	replayed, err := Start(context.Background(), ops, clock, testSpec(id))

	require.NoError(t, err)
	assert.Equal(t, finished, replayed)
	_, err = Start(context.Background(), ops, clock, testSpec(otherID))
	require.NoError(t, err)
}

func TestStartWithAnIntentStoresItInTheSameWrite(t *testing.T) {
	t.Parallel()

	const id = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d003"
	ops, db := newOps(t)
	spec := testSpec(id)
	spec.Intent = &Intent{
		Origin:        origin.User(),
		Action:        &domainoperation.Action{ID: "thread.create", Target: id, Values: []byte(`{"prompt":"hi"}`)},
		Consent:       consent.DiscardWorkAtRisk,
		ResumeConsent: consent.DiscardWorkAtRisk,
	}

	op, err := Start(context.Background(), ops, newClock(), spec)

	require.NoError(t, err)
	assert.Len(t, factsOf(t, db), 1)
	found := mustFind(t, ops, id)
	assert.Equal(t, op, found)
	assert.True(t, found.Origin.IsUser())
	assert.Equal(t, spec.Intent.Action, found.Action)
	assert.Equal(t, consent.DiscardWorkAtRisk, found.Consent)
	assert.Equal(t, consent.DiscardWorkAtRisk, found.ResumeConsent)
}

func withID(
	spec Spec,
	id string,
) Spec {
	spec.ID = id
	return spec
}
