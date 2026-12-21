package command_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func orders(
	mem *memory,
) (
	byID map[string]int,
) {
	byID = map[string]int{}
	for _, s := range mem.rows {
		byID[s.ID] = s.Order
	}
	return byID
}

func TestReorder(t *testing.T) {
	tests := []struct {
		name   string
		start  []space.Space
		id     string
		target int
		want   map[string]int
	}{
		{
			name:   "moves to the front",
			start:  []space.Space{{ID: "a"}, {ID: "b", Order: 1}, {ID: "c", Order: 2}},
			id:     "c",
			target: 0,
			want:   map[string]int{"a": 1, "b": 2, "c": 0},
		},
		{
			name:   "clamps past the end",
			start:  []space.Space{{ID: "a"}, {ID: "b", Order: 1}, {ID: "c", Order: 2}},
			id:     "a",
			target: 99,
			want:   map[string]int{"a": 2, "b": 0, "c": 1},
		},
		{
			name:   "clamps below zero",
			start:  []space.Space{{ID: "a"}, {ID: "b", Order: 1}, {ID: "c", Order: 2}},
			id:     "b",
			target: -3,
			want:   map[string]int{"a": 1, "b": 0, "c": 2},
		},
		{
			name:   "closes gaps and breaks ties by id",
			start:  []space.Space{{ID: "b", Order: 7}, {ID: "a", Order: 7}, {ID: "c", Order: 9}},
			id:     "c",
			target: 1,
			want:   map[string]int{"a": 0, "c": 1, "b": 2},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exec, mem := newExecutor(tt.start...)

			got, err := exec.Reorder(context.Background(), tt.id, tt.target)

			require.NoError(t, err)
			assert.Equal(t, tt.want[tt.id], got.Order)
			assert.Equal(t, tt.want, orders(mem))
		})
	}
}

func TestReorder_RepeatedMoveWritesNothing(t *testing.T) {
	ctx := context.Background()
	exec, mem := newExecutor(space.Space{ID: "a"}, space.Space{ID: "b", Order: 1})
	_, err := exec.Reorder(ctx, "b", 0)
	require.NoError(t, err)

	_, err = exec.Reorder(ctx, "b", 0)

	require.NoError(t, err)
	assert.Equal(t, map[string]int{"b": 0, "a": 1}, orders(mem))
}

func TestReorder_UnknownIDIsNotFound(t *testing.T) {
	exec, _ := newExecutor(space.Space{ID: "a"})

	_, err := exec.Reorder(context.Background(), "nope", 0)

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

var errSave = errors.New("save refused")

type refusing struct {
	memory
}

func (r *refusing) Save(
	_ context.Context,
	_ space.Space,
) error {
	return errSave
}

type refusingUnit struct {
	committed *refusing
}

func (u *refusingUnit) Atomically(
	_ context.Context,
	fn func(tx *refusing) error,
) error {
	return fn(u.committed)
}

func TestWrite_RefusedSaveFailsTheCommand(t *testing.T) {
	store := &refusing{memory: memory{rows: []space.Space{{ID: "s1", Name: "Work"}}}}
	exec := command.New[*refusing](&refusingUnit{committed: store})

	_, err := exec.Rename(context.Background(), "s1", "Home")

	require.ErrorIs(t, err, errSave)
	assert.Equal(t, "Work", store.rows[0].Name)
}
