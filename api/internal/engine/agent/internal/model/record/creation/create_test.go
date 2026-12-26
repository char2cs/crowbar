package creation_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/creation"

	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	spaceID  = "s1"
	threadID = "t1"
)

type records struct {
	rows map[string]*record.Record
}

type harness struct {
	Records *records
}

func createdAt() time.Time {
	return time.Unix(100, 0).UTC()
}

func open(
	t *testing.T,
) harness {
	t.Helper()
	return harness{Records: &records{rows: map[string]*record.Record{}}}
}

func (r *records) Apply(
	_ context.Context,
	c asynxModels.Command[record.Record],
) (
	record.Record,
	error,
) {
	current := r.rows[c.AggregateID()]
	if err := c.Validate(current); err != nil {
		return record.Record{}, err
	}
	next := c.EmitEvent(current)
	r.rows[c.AggregateID()] = &next
	return next, nil
}

func (r *records) Get(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	current, ok := r.rows[id]
	if !ok {
		return record.Record{}, record.ErrNotFound
	}
	return *current, nil
}

func (h harness) Create(
	t *testing.T,
	id string,
	space string,
) {
	t.Helper()
	_, err := h.Records.Apply(t.Context(), creation.Create{
		ID: id, SpaceID: space, Cwd: "/work", Surface: model.SurfaceChat, ProviderID: "claude", Now: createdAt(),
	})
	require.NoError(t, err)
}

func TestRecordCreate(t *testing.T) {
	h := open(t)

	got, err := h.Records.Apply(t.Context(), creation.Create{
		ID: "new", SpaceID: spaceID, Cwd: "/w", Surface: "terminal", ProviderID: "codex", CreatedBy: "git", Now: createdAt(),
	})

	require.NoError(t, err)
	assert.Equal(t, record.Record{
		ID: "new", SpaceID: spaceID, Cwd: "/w", Surface: "terminal", ProviderID: "codex", CreatedBy: "git", CreatedAt: createdAt(),
	}, got)
}

func TestRecordCreate_RejectsMissingIDs(t *testing.T) {
	h := open(t)
	tests := []struct {
		name    string
		command creation.Create
	}{
		{"missing id", creation.Create{SpaceID: spaceID}},
		{"missing space", creation.Create{ID: "x"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := h.Records.Apply(t.Context(), tc.command)

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}

func TestRecordCreate_RejectsAnExistingID(t *testing.T) {
	h := open(t)
	h.Create(t, "taken", spaceID)

	_, err := h.Records.Apply(t.Context(), creation.Create{ID: "taken", SpaceID: spaceID})

	var coded *problem.Error
	require.ErrorAs(t, err, &coded)
	assert.Equal(t, problem.IDConflict, coded.Code)
}
