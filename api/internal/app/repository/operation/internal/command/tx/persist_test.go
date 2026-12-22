package tx_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func baseTime() time.Time {
	return time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
}

func TestPersistPrunesSettledPastTheNewest500(t *testing.T) {
	t.Parallel()

	tests := []pruneCase{
		{name: "under the limit keeps all", settled: 10, wantSettled: 10},
		{name: "past the limit keeps the newest", settled: tx.RetainedSettled + 3, wantSettled: tx.RetainedSettled},
		{name: "never prunes an open operation", settled: tx.RetainedSettled + 3, open: 2, wantSettled: tx.RetainedSettled},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type pruneCase struct {
	name        string
	settled     int
	open        int
	wantSettled int
}

func (c pruneCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := NewOps(t)
	require.NoError(t, ops.Atomically(context.Background(), func(session store.Tx) error {
		return seed(context.Background(), session, c.open, c.settled)
	}))

	all, err := ops.All(context.Background())

	require.NoError(t, err)
	assert.Len(t, all, c.wantSettled+c.open)
	assert.Equal(t, c.settled <= tx.RetainedSettled, findIn(t, ops, "done-0000") != nil)
	assert.NotNil(t, findIn(t, ops, fmt.Sprintf("done-%04d", c.settled-1)))
}

func seed(
	ctx context.Context,
	unit store.Tx,
	open int,
	settled int,
) error {
	for i := range open {
		running := operationAt(fmt.Sprintf("open-%d", i), domainoperation.Running, baseTime())
		if err := unit.Save(ctx, running, []byte("fact")); err != nil {
			return err
		}
	}
	for i := range settled - 1 {
		done := operationAt(fmt.Sprintf("done-%04d", i), domainoperation.Succeeded, baseTime().Add(time.Duration(i)*time.Second))
		if err := unit.Save(ctx, done, []byte("fact")); err != nil {
			return err
		}
	}
	newest := operationAt(fmt.Sprintf("done-%04d", settled-1), domainoperation.Succeeded, baseTime().Add(time.Duration(settled)*time.Second))
	_, err := tx.Persist(ctx, unit, newest)
	return err
}

func TestEncodeChanged(t *testing.T) {
	t.Parallel()

	tests := []encodeCase{
		{
			name:  "scoped to a space",
			space: TestSpace,
			want:  `{"id":"ID","name":"operation.changed","target":"op-1","space":"space-1","payload":{"id":"op-1","kind":"git.worktree-add","label":"","space":"space-1","state":"running","items":[],"lease":{"until":"0001-01-01T00:00:00Z"},"dismissed":false,"version":0,"origin":{},"consent":false,"resumeConsent":false,"attempt":0,"createdAt":"2026-12-07T00:00:00Z","updatedAt":"2026-12-07T00:00:00Z"}}`,
		},
		{
			name: "no space",
			want: `{"id":"ID","name":"operation.changed","target":"op-1","payload":{"id":"op-1","kind":"git.worktree-add","label":"","space":"","state":"running","items":[],"lease":{"until":"0001-01-01T00:00:00Z"},"dismissed":false,"version":0,"origin":{},"consent":false,"resumeConsent":false,"attempt":0,"createdAt":"2026-12-07T00:00:00Z","updatedAt":"2026-12-07T00:00:00Z"}}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type encodeCase struct {
	name  string
	space string
	want  string
}

func (c encodeCase) check(t *testing.T) {
	t.Parallel()

	op := operationAt("op-1", domainoperation.Running, baseTime())
	op.Space = c.space

	fact, err := tx.EncodeChanged(op)

	require.NoError(t, err)
	var decoded journal.Envelope
	require.NoError(t, json.Unmarshal(fact, &decoded))
	assert.Equal(t, event.OperationChanged, decoded.Name)
	assert.Equal(t, "op-1", decoded.Target)
	assert.Equal(t, journal.SpaceUnlessEmpty(c.space), decoded.Space)
	assert.NotEmpty(t, decoded.ID)
	assert.Equal(t, c.want, strings.Replace(string(fact), decoded.ID, "ID", 1))
	var payload domainoperation.Operation
	require.NoError(t, json.Unmarshal(decoded.Payload, &payload))
	assert.Equal(t, domainoperation.Running, payload.State)
}

func TestTouchedBumpsVersionAndTime(t *testing.T) {
	t.Parallel()

	op := tx.Touched(domainoperation.Operation{Version: 4}, baseTime())

	assert.Equal(t, 5, op.Version)
	assert.Equal(t, baseTime(), op.UpdatedAt)
}

func operationAt(
	id string,
	state domainoperation.State,
	at time.Time,
) domainoperation.Operation {
	return domainoperation.Operation{
		ID:        id,
		Kind:      TestKind,
		State:     state,
		Items:     []domainoperation.Item{},
		CreatedAt: at,
		UpdatedAt: at,
	}
}

func findIn(
	t *testing.T,
	ops store.Operations,
	id string,
) *domainoperation.Operation {
	t.Helper()
	found, err := ops.ByID(context.Background(), id)
	require.NoError(t, err)
	return found
}
