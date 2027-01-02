package command_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type memory struct {
	rows      []space.Space
	announced []string
	silent    error
}

func (m *memory) Announce(
	_ context.Context,
	name event.Name,
	s space.Space,
) error {
	m.announced = append(m.announced, name.String()+" "+s.ID)
	return m.silent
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

func (m *memory) Delete(
	_ context.Context,
	id string,
) error {
	m.rows = slices.DeleteFunc(m.rows, func(r space.Space) bool { return r.ID == id })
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
		rows:      slices.Clone(u.committed.rows),
		announced: slices.Clone(u.committed.announced),
		silent:    u.committed.silent,
	}
	if err := fn(work); err != nil {
		return err
	}
	u.committed.rows = work.rows
	u.committed.announced = work.announced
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
		name     string
		existing []space.Space
		want     space.Space
	}{
		{
			name: "stores a new space with order zero",
			want: space.Space{ID: "s1", Name: "Work", Root: "/work"},
		},
		{
			name:     "appends after the highest order",
			existing: []space.Space{{ID: "a", Order: 0}, {ID: "b", Order: 1}},
			want:     space.Space{ID: "s1", Name: "Work", Root: "/work", Order: 2},
		},
		{
			name:     "returns the existing space for a known id",
			existing: []space.Space{{ID: "s1", Name: "Kept", Root: "/kept", Order: 3}},
			want:     space.Space{ID: "s1", Name: "Kept", Root: "/kept", Order: 3},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exec, _ := newExecutor(tt.existing...)

			got, err := exec.Create(context.Background(), "s1", "Work", "/work", "")

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCreate_EmptyIDIsRefused(t *testing.T) {
	exec, _ := newExecutor()

	_, err := exec.Create(context.Background(), "", "Work", "/work", "")

	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
}

func TestRename(t *testing.T) {
	tests := []struct {
		name string
		to   string
		want string
	}{
		{name: "trims the new name", to: "  Home ", want: "Home"},
		{name: "same name writes nothing", to: "Work", want: "Work"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exec, _ := newExecutor(space.Space{ID: "s1", Name: "Work"})

			got, err := exec.Rename(context.Background(), "s1", tt.to)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got.Name)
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
			exec, _ := newExecutor(space.Space{ID: "s1", Name: "Work"})

			_, err := exec.Rename(context.Background(), tt.id, tt.to)

			assert.Equal(t, tt.wantCode, problem.CodeOf(err))
		})
	}
}

func TestSetImage_BumpsTheVersionAndDropsTheEmoji(t *testing.T) {
	exec, mem := newExecutor(space.Space{ID: "s1", Icon: space.Icon{Emoji: "x", ImageVersion: 4}})

	got, err := exec.SetImage(context.Background(), "s1")

	require.NoError(t, err)
	assert.Equal(t, space.Icon{HasImage: true, ImageVersion: 5}, got.Icon)
	assert.Equal(t, got.Icon, mem.rows[0].Icon)
}

func TestSetEmoji_ReplacesTheImageAndKeepsTheVersion(t *testing.T) {
	exec, mem := newExecutor(space.Space{ID: "s1", Icon: space.Icon{HasImage: true, ImageVersion: 4}})

	got, err := exec.SetEmoji(context.Background(), "s1", "R")

	require.NoError(t, err)
	assert.Equal(t, space.Icon{Emoji: "R", ImageVersion: 4}, got.Icon)
	assert.Equal(t, got.Icon, mem.rows[0].Icon)
}

func TestClearIcon_KeepsTheVersion(t *testing.T) {
	exec, mem := newExecutor(space.Space{ID: "s1", Icon: space.Icon{Emoji: "x", ImageVersion: 4}})

	got, err := exec.ClearIcon(context.Background(), "s1")

	require.NoError(t, err)
	assert.Equal(t, space.Icon{ImageVersion: 4}, got.Icon)
	assert.Equal(t, got.Icon, mem.rows[0].Icon)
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

func idsOf(
	rows []space.Space,
) (
	ids []string,
) {
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	return ids
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want []string
		code problem.Code
	}{
		{"removes only the named space", "s1", []string{"s2"}, ""},
		{"an unknown id is not found and removes nothing", "nope", []string{"s1", "s2"}, problem.NotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			exec, mem := newExecutor(space.Space{ID: "s1"}, space.Space{ID: "s2"})

			err := exec.Delete(context.Background(), tc.id)

			assert.Equal(t, tc.code, codeOfOrEmpty(err))
			assert.Equal(t, tc.want, idsOf(mem.rows))
		})
	}
}

func codeOfOrEmpty(
	err error,
) problem.Code {
	if err == nil {
		return ""
	}
	return problem.CodeOf(err)
}

type importCase struct {
	name     string
	existing []space.Space
	imported space.Space
	want     []space.Space
	code     problem.Code
}

func TestImport(t *testing.T) {
	carried := space.Space{ID: "s1", Name: "Work", Root: "/work", Icon: space.Icon{Emoji: "x", ImageVersion: 3}, Order: 4}
	tests := []importCase{
		{
			name:     "keeps the carried order and icon",
			imported: carried,
			want:     []space.Space{carried},
		},
		{
			name:     "leaves a space already present untouched",
			existing: []space.Space{{ID: "s1", Name: "Renamed", Root: "/work", Order: 0}},
			imported: carried,
			want:     []space.Space{{ID: "s1", Name: "Renamed", Root: "/work", Order: 0}},
		},
		{
			name:     "adds beside another space",
			existing: []space.Space{{ID: "a", Order: 0}},
			imported: carried,
			want:     []space.Space{{ID: "a", Order: 0}, carried},
		},
		{
			name:     "refuses a space without an id",
			imported: space.Space{Name: "Work"},
			code:     problem.InvalidArgument,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c importCase) check(t *testing.T) {
	exec, store := newExecutor(c.existing...)

	err := exec.Import(context.Background(), c.imported)

	assert.Equal(t, c.code, codeOfOrEmpty(err))
	if c.code != "" {
		return
	}
	require.NoError(t, err)
	assert.Equal(t, c.want, store.rows)
}

func TestAnnouncements(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		act  func(exec *command.Executor[*memory]) error
		want []string
	}{
		{"delete", func(exec *command.Executor[*memory]) error {
			return exec.Delete(ctx, "s1")
		}, []string{"space.deleted s1"}},
		{"reorder announces every shifted space", func(exec *command.Executor[*memory]) error {
			_, err := exec.Reorder(ctx, "s2", 0)
			return err
		}, []string{"space.changed s2", "space.changed s1"}},
		{"import is silent", func(exec *command.Executor[*memory]) error {
			return exec.Import(ctx, space.Space{ID: "s9"})
		}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			exec, mem := newExecutor(space.Space{ID: "s1"}, space.Space{ID: "s2", Order: 1})

			require.NoError(t, tc.act(exec))

			assert.Equal(t, tc.want, mem.announced)
		})
	}
}

func TestAnnouncements_ARefusedAnnouncementLeavesNothingWritten(t *testing.T) {
	exec, mem := newExecutor(space.Space{ID: "s1", Name: "Work"})
	mem.silent = assert.AnError

	_, err := exec.Rename(context.Background(), "s1", "Home")

	require.ErrorIs(t, err, assert.AnError)
	assert.Equal(t, "Work", mem.rows[0].Name)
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
