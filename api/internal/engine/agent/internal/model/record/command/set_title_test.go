package command_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/creation"

	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/command"

	"github.com/stretchr/testify/assert"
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

func title(
	text string,
	source string,
) command.SetTitle {
	return command.SetTitle{ThreadID: threadID, Title: text, Source: source}
}

func TestRecordSetTitle(t *testing.T) {
	tests := []struct {
		name   string
		steps  []command.SetTitle
		title  string
		locked bool
	}{
		{"auto title stays unlocked", []command.SetTitle{title("Auto", "model")}, "Auto", false},
		{"user title locks", []command.SetTitle{title("Mine", "user")}, "Mine", true},
		{"auto after auto replaces", []command.SetTitle{title("A", "model"), title("B", "model")}, "B", false},
		{"user after user replaces", []command.SetTitle{title("Mine", "user"), title("Again", "user")}, "Again", true},
		{"user after auto locks", []command.SetTitle{title("Auto", "model"), title("Mine", "user")}, "Mine", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := open(t)
			h.Create(t, threadID, spaceID)
			got := applyAll(t, h, tc.steps)

			assert.Equal(t, tc.title, got.Title)
			assert.Equal(t, tc.locked, got.TitleLocked)
		})
	}
}

func TestRecordSetTitle_ALockedTitleRejectsAutomaticSources(t *testing.T) {
	h := open(t)
	h.Create(t, threadID, spaceID)
	_, err := h.Records.Apply(t.Context(), title("Mine", "user"))
	require.NoError(t, err)

	_, err = h.Records.Apply(t.Context(), title("Auto", "model"))

	require.ErrorIs(t, err, asynxModels.ErrValidation)
	kept, getErr := h.Records.Get(t.Context(), threadID)
	require.NoError(t, getErr)
	assert.Equal(t, "Mine", kept.Title)
}

func applyAll(
	t *testing.T,
	h harness,
	steps []command.SetTitle,
) (
	last record.Record,
) {
	t.Helper()
	for _, step := range steps {
		applied, err := h.Records.Apply(t.Context(), step)
		require.NoError(t, err)
		last = applied
	}
	return last
}
