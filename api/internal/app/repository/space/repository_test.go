package space_test

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	repo "github.com/char2cs/crowbar/api/internal/app/repository/space"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

var _ structure.SpaceRecords = repo.Remover(nil)

type handle struct {
	repo.Remover
	repo.Reader
	repo.Creator
	repo.Editor
	repo.Icons
}

func open(
	t *testing.T,
	path string,
) handle {
	t.Helper()
	db, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		_ = sqlDB.Close()
	})
	roles, err := repo.New(db)
	require.NoError(t, err)
	return handle{Remover: roles.Remover, Reader: roles.Reader, Creator: roles.Creator, Editor: roles.Editor, Icons: roles.Icons}
}

func TestRepository_SurvivesReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "space.db")
	first := open(t, path)
	_, err := first.Create(ctx, "s1", "Work", "/work")
	require.NoError(t, err)

	reopened := open(t, path)

	got, err := reopened.Get(ctx, "s1")
	require.NoError(t, err)
	assert.Equal(t, space.Space{ID: "s1", Name: "Work", Root: "/work"}, got)
}

func TestRepository_Delete(t *testing.T) {
	tests := []struct {
		name string
		id   string
		code problem.Code
	}{
		{"a space is removed", "s1", ""},
		{"an unknown space is not found", "ghost", problem.NotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			h := open(t, filepath.Join(t.TempDir(), "space.db"))
			_, err := h.Create(ctx, "s1", "Work", "/work")
			require.NoError(t, err)

			err = h.Delete(ctx, tc.id)

			assert.Equal(t, tc.code, codeOf(err))
			_, getErr := h.Get(ctx, "s1")
			assert.Equal(t, tc.id != "s1", getErr == nil)
		})
	}
}

func codeOf(
	err error,
) problem.Code {
	if err == nil {
		return ""
	}
	return problem.CodeOf(err)
}

func TestRepository_CommandsPersist(t *testing.T) {
	ctx := context.Background()
	r := open(t, filepath.Join(t.TempDir(), "space.db"))

	created, err := r.Create(ctx, "s1", "Work", "/work")
	require.NoError(t, err)
	again, err := r.Create(ctx, "s1", "Other", "/other")
	require.NoError(t, err)
	renamed, err := r.Rename(ctx, "s1", " Home ")
	require.NoError(t, err)
	iconed, err := r.SetEmoji(ctx, "s1", "R")
	require.NoError(t, err)
	imaged, err := r.SetImage(ctx, "s1")
	require.NoError(t, err)
	cleared, err := r.ClearIcon(ctx, "s1")
	require.NoError(t, err)

	assert.Equal(t, created, again)
	assert.Equal(t, "Home", renamed.Name)
	assert.Equal(t, space.Icon{Emoji: "R"}, iconed.Icon)
	assert.Equal(t, space.Icon{HasImage: true, ImageVersion: 1}, imaged.Icon)
	assert.Equal(t, space.Icon{ImageVersion: 1}, cleared.Icon)
	stored, err := r.Get(ctx, "s1")
	require.NoError(t, err)
	assert.Equal(t, cleared, stored)
}

func TestRepository_ReorderKeepsOrderGapFree(t *testing.T) {
	ctx := context.Background()
	r := open(t, filepath.Join(t.TempDir(), "space.db"))
	for _, id := range []string{"a", "b", "c"} {
		_, err := r.Create(ctx, id, id, "/"+id)
		require.NoError(t, err)
	}

	moved, err := r.Reorder(ctx, "c", 0)

	require.NoError(t, err)
	assert.Equal(t, 0, moved.Order)
	listed, err := r.List(ctx)
	require.NoError(t, err)
	got := map[string]int{}
	for _, s := range listed {
		got[s.ID] = s.Order
	}
	assert.Equal(t, map[string]int{"a": 1, "b": 2, "c": 0}, got)
}

func TestRepository_UnknownIDIsNotFound(t *testing.T) {
	ctx := context.Background()
	r := open(t, filepath.Join(t.TempDir(), "space.db"))
	_, getErr := r.Get(ctx, "nope")
	_, renameErr := r.Rename(ctx, "nope", "x")
	_, reorderErr := r.Reorder(ctx, "nope", 0)

	for _, err := range []error{getErr, renameErr, reorderErr} {
		require.ErrorIs(t, err, problem.ErrNotFound)
	}
}

type announced struct {
	ID      string     `json:"id"`
	Name    event.Name `json:"name"`
	Target  string     `json:"target"`
	Space   string     `json:"space"`
	Payload struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Order int    `json:"order"`
		Emoji string `json:"emoji"`
	} `json:"payload"`
}

func factsAfter(
	t *testing.T,
	box *outbox.Outbox,
	after int64,
) (
	facts []announced,
	last int64,
) {
	t.Helper()
	entries, err := box.ReadFrom(context.Background(), after, 100)
	require.NoError(t, err)
	last = after
	for _, entry := range entries {
		var got announced
		require.NoError(t, json.Unmarshal(entry.Fact, &got))
		assert.NotEmpty(t, got.ID)
		assert.Equal(t, got.Target, got.Space)
		assert.Equal(t, got.Target, got.Payload.ID)
		facts = append(facts, got)
		last = entry.Seq
	}
	return facts, last
}

func described(
	facts []announced,
) (
	out []string,
) {
	for _, fact := range facts {
		out = append(out, fmt.Sprintf("%s %s %q %d %q",
			fact.Name, fact.Target, fact.Payload.Name, fact.Payload.Order, fact.Payload.Emoji))
	}
	return out
}

type change func(
	ctx context.Context,
	h handle,
) error

func createThird(
	ctx context.Context,
	h handle,
) error {
	_, err := h.Create(ctx, "s3", "Third", "/third")
	return err
}

func createKnown(
	ctx context.Context,
	h handle,
) error {
	_, err := h.Create(ctx, "s1", "Other", "/other")
	return err
}

func renameTo(
	name string,
) change {
	return func(
		ctx context.Context,
		h handle,
	) error {
		_, err := h.Rename(ctx, "s1", name)
		return err
	}
}

func reorderSecondFirst(
	ctx context.Context,
	h handle,
) error {
	_, err := h.Reorder(ctx, "s2", 0)
	return err
}

func setEmoji(
	ctx context.Context,
	h handle,
) error {
	_, err := h.SetEmoji(ctx, "s1", "R")
	return err
}

func setImage(
	ctx context.Context,
	h handle,
) error {
	_, err := h.SetImage(ctx, "s1")
	return err
}

func clearIcon(
	ctx context.Context,
	h handle,
) error {
	_, err := h.ClearIcon(ctx, "s1")
	return err
}

func deleteSpace(
	id string,
) change {
	return func(
		ctx context.Context,
		h handle,
	) error {
		return h.Delete(ctx, id)
	}
}

type factCase struct {
	name   string
	act    change
	refuse problem.Code
	want   []string
}

func TestRepository_EveryChangeWritesItsFact(t *testing.T) {
	tests := []factCase{
		{"create", createThird, "", []string{`space.changed s3 "Third" 2 ""`}},
		{"create of a known space", createKnown, "", nil},
		{"rename", renameTo("Home"), "", []string{`space.changed s1 "Home" 0 ""`}},
		{"rename to the same name", renameTo("First"), "", nil},
		{"reorder", reorderSecondFirst, "", []string{`space.changed s2 "Second" 0 ""`, `space.changed s1 "First" 1 ""`}},
		{"emoji icon", setEmoji, "", []string{`space.changed s1 "First" 0 "R"`}},
		{"image icon", setImage, "", []string{`space.changed s1 "First" 0 ""`}},
		{"cleared icon that was never set", clearIcon, "", nil},
		{"delete", deleteSpace("s2"), "", []string{`space.deleted s2 "Second" 1 ""`}},
		{"delete of an unknown space", deleteSpace("ghost"), problem.NotFound, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c factCase) check(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "space.db")
	h := open(t, path)
	_, err := h.Create(ctx, "s1", "First", "/first")
	require.NoError(t, err)
	_, err = h.Create(ctx, "s2", "Second", "/second")
	require.NoError(t, err)
	box := openBox(t, path)
	_, seen := factsAfter(t, box, 0)

	assert.Equal(t, c.refuse, codeOf(c.act(ctx, h)))

	got, _ := factsAfter(t, box, seen)
	assert.Equal(t, c.want, described(got))
}

func openBox(
	t *testing.T,
	path string,
) *outbox.Outbox {
	t.Helper()
	db, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		_ = sqlDB.Close()
	})
	box, err := outbox.New(context.Background(), db)
	require.NoError(t, err)
	return box
}
