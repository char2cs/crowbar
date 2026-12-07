package command_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

var errAppend = errors.New("append refused")

type memory struct {
	rows     []space.Space
	facts    [][]byte
	failFact bool
}

func (m *memory) All(
	_ context.Context,
) (
	[]space.Space,
	error,
) {
	return slices.Clone(m.rows), nil
}

func (m *memory) Save(
	_ context.Context,
	s space.Space,
) error {
	at := slices.IndexFunc(m.rows, func(r space.Space) bool { return r.ID == s.ID })
	if at < 0 {
		m.rows = append(m.rows, s)
		return nil
	}
	m.rows[at] = s
	return nil
}

func (m *memory) Append(
	_ context.Context,
	fact []byte,
) error {
	if m.failFact {
		return errAppend
	}
	m.facts = append(m.facts, fact)
	return nil
}

type unit struct {
	committed *memory
}

func (u *unit) Atomically(
	_ context.Context,
	fn func(tx *memory) error,
) error {
	work := &memory{
		rows:     slices.Clone(u.committed.rows),
		facts:    slices.Clone(u.committed.facts),
		failFact: u.committed.failFact,
	}
	if err := fn(work); err != nil {
		return err
	}
	u.committed.rows = work.rows
	u.committed.facts = work.facts
	return nil
}

func newExecutor(
	spaces ...space.Space,
) (
	exec *command.Executor[*memory],
	store *memory,
) {
	store = &memory{rows: spaces}
	return command.New[*memory](&unit{committed: store}), store
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name      string
		existing  []space.Space
		want      space.Space
		wantFacts int
	}{
		{
			name:      "stores a new space with order zero",
			want:      space.Space{ID: "s1", Name: "Work", Root: "/work"},
			wantFacts: 1,
		},
		{
			name:     "returns the existing space for a known id",
			existing: []space.Space{{ID: "s1", Name: "Kept", Root: "/kept", Order: 3}},
			want:     space.Space{ID: "s1", Name: "Kept", Root: "/kept", Order: 3},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exec, mem := newExecutor(tt.existing...)

			got, err := exec.Create(context.Background(), "s1", "Work", "/work")

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			assert.Len(t, mem.facts, tt.wantFacts)
		})
	}
}

func TestCreate_EmptyIDIsRefused(t *testing.T) {
	exec, mem := newExecutor()

	_, err := exec.Create(context.Background(), "", "Work", "/work")

	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
	assert.Empty(t, mem.facts)
}

func TestRename(t *testing.T) {
	tests := []struct {
		name      string
		to        string
		want      string
		wantFacts int
	}{
		{name: "trims the new name", to: "  Home ", want: "Home", wantFacts: 1},
		{name: "same name writes nothing", to: "Work", want: "Work"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exec, mem := newExecutor(space.Space{ID: "s1", Name: "Work"})

			got, err := exec.Rename(context.Background(), "s1", tt.to)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got.Name)
			assert.Len(t, mem.facts, tt.wantFacts)
		})
	}
}

func TestRename_Refusals(t *testing.T) {
	tests := []struct {
		name     string
		id       string
		to       string
		wantCode problem.Code
	}{
		{name: "blank name", id: "s1", to: " ", wantCode: problem.InvalidArgument},
		{name: "unknown id", id: "nope", to: "x", wantCode: problem.NotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exec, mem := newExecutor(space.Space{ID: "s1", Name: "Work"})

			_, err := exec.Rename(context.Background(), tt.id, tt.to)

			assert.Equal(t, tt.wantCode, problem.CodeOf(err))
			assert.Empty(t, mem.facts)
		})
	}
}

func TestSetImage_BumpsTheVersionAndDropsTheEmoji(t *testing.T) {
	exec, mem := newExecutor(space.Space{ID: "s1", Icon: space.Icon{Emoji: "x", ImageVersion: 4}})

	got, err := exec.SetImage(context.Background(), "s1")

	require.NoError(t, err)
	assert.Equal(t, space.Icon{HasImage: true, ImageVersion: 5}, got.Icon)
	assert.Equal(t, got.Icon, mem.rows[0].Icon)
	assert.Len(t, mem.facts, 1)
}

func TestSetEmoji_ReplacesTheImageAndKeepsTheVersion(t *testing.T) {
	exec, mem := newExecutor(space.Space{ID: "s1", Icon: space.Icon{HasImage: true, ImageVersion: 4}})

	got, err := exec.SetEmoji(context.Background(), "s1", "R")

	require.NoError(t, err)
	assert.Equal(t, space.Icon{Emoji: "R", ImageVersion: 4}, got.Icon)
	assert.Equal(t, got.Icon, mem.rows[0].Icon)
	assert.Len(t, mem.facts, 1)
}

func TestClearIcon_KeepsTheVersion(t *testing.T) {
	exec, mem := newExecutor(space.Space{ID: "s1", Icon: space.Icon{Emoji: "x", ImageVersion: 4}})

	got, err := exec.ClearIcon(context.Background(), "s1")

	require.NoError(t, err)
	assert.Equal(t, space.Icon{ImageVersion: 4}, got.Icon)
	assert.Equal(t, got.Icon, mem.rows[0].Icon)
	assert.Len(t, mem.facts, 1)
}

func TestIcon_UnknownIDIsNotFound(t *testing.T) {
	ctx := context.Background()
	exec, _ := newExecutor()
	_, imageErr := exec.SetImage(ctx, "nope")
	_, emojiErr := exec.SetEmoji(ctx, "nope", "x")
	_, clearErr := exec.ClearIcon(ctx, "nope")

	for _, err := range []error{imageErr, emojiErr, clearErr} {
		assert.Equal(t, problem.NotFound, problem.CodeOf(err))
	}
}
