package space_test

import (
	"context"
	"errors"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model/spaceargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/creation"
	spacecreate "github.com/char2cs/crowbar/api/internal/app/usecase/space/creation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/editing"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/removal"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestEveryMethodRefusesAnEmptyIDBeforeCallingAnyone(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	tests := []struct {
		name string
		call func(r rig) error
	}{
		{"get", func(r rig) error { _, err := r.Get(ctx, " "); return err }},
		{"create", func(r rig) error { _, err := r.Create(ctx, "", "Work", "/work"); return err }},
		{"rename", func(r rig) error { _, err := r.Rename(ctx, "", "Work"); return err }},
		{"reorder", func(r rig) error { _, err := r.Reorder(ctx, "", 1); return err }},
		{"set image", func(r rig) error { _, err := r.SetImage(ctx, ""); return err }},
		{"set emoji", func(r rig) error { _, err := r.SetEmoji(ctx, "", "x"); return err }},
		{"clear icon", func(r rig) error { _, err := r.ClearIcon(ctx, ""); return err }},
		{"delete", func(r rig) error { return r.Delete(ctx, "") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			w := seeded("a")

			err := tc.call(newRig(t, w))

			require.ErrorIs(t, err, spaceargument.ErrIDEmpty)
			assert.Empty(t, w.deleted)
			assert.Zero(t, w.creates)
		})
	}
}

func TestDeleteGoesThroughTheStructureFlowOnly(t *testing.T) {
	t.Parallel()

	w := seeded("a")

	err := newRig(t, w).Delete(context.Background(), "a")

	require.NoError(t, err)
	assert.Equal(t, []string{"a"}, w.deleted)
	assert.Len(t, w.spaces, 1)
}

func TestDeleteWrapsTheFlowError(t *testing.T) {
	t.Parallel()

	refused := errors.New("work at risk")
	w := seeded("a")
	w.deleteErr = refused

	err := newRig(t, w).Delete(context.Background(), "a")

	assert.ErrorIs(t, err, refused)
}

func TestGetServesAKnownSpace(t *testing.T) {
	t.Parallel()

	got, err := newRig(t, seeded("a")).Get(context.Background(), "a")

	require.NoError(t, err)
	assert.Equal(t, "a", got.ID)
}

func TestGetRefusesAnUnknownSpace(t *testing.T) {
	t.Parallel()

	_, err := newRig(t, seeded("a")).Get(context.Background(), "zzz")

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestSetImageBumpsTheImageVersion(t *testing.T) {
	t.Parallel()

	got, err := newRig(t, seeded("a")).SetImage(context.Background(), "a")

	require.NoError(t, err)
	assert.Equal(t, domainspace.Icon{HasImage: true, ImageVersion: 1}, got.Icon)
}

func TestSetEmojiStoresTheEmoji(t *testing.T) {
	t.Parallel()

	got, err := newRig(t, seeded("a")).SetEmoji(context.Background(), "a", "x")

	require.NoError(t, err)
	assert.Equal(t, domainspace.Icon{Emoji: "x"}, got.Icon)
}

func TestClearIconDropsTheIcon(t *testing.T) {
	t.Parallel()

	rigged := newRig(t, seeded("a"))
	_, err := rigged.SetEmoji(context.Background(), "a", "x")
	require.NoError(t, err)

	got, err := rigged.ClearIcon(context.Background(), "a")

	require.NoError(t, err)
	assert.Equal(t, domainspace.Icon{}, got.Icon)
}

func TestIconsRefuseAnUnknownSpace(t *testing.T) {
	t.Parallel()

	rigged := newRig(t, seeded("a"))
	_, image := rigged.SetImage(context.Background(), "zzz")
	_, emoji := rigged.SetEmoji(context.Background(), "zzz", "x")
	_, cleared := rigged.ClearIcon(context.Background(), "zzz")

	assert.Equal(t, problem.NotFound, problem.CodeOf(image))
	assert.Equal(t, problem.NotFound, problem.CodeOf(emoji))
	assert.Equal(t, problem.NotFound, problem.CodeOf(cleared))
}

func TestListHidesASpaceWhoseDeleteIsUnfinished(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		op   domainoperation.Operation
		want []string
	}{
		{"no operation", domainoperation.Operation{}, []string{"a", "b"}},
		{"running delete", deleteOfB(domainoperation.Running), []string{"a"}},
		{"accepted delete", deleteOfB(domainoperation.Accepted), []string{"a"}},
		{"failed delete", deleteOfB(domainoperation.Failed), []string{"a"}},
		{"lapsed delete", deleteOfB(domainoperation.Lapsed), []string{"a"}},
		{"cancelled delete", deleteOfB(domainoperation.Cancelled), []string{"a", "b"}},
		{"succeeded delete", deleteOfB(domainoperation.Succeeded), []string{"a", "b"}},
		{"other kind", operationOf("b", "thread.create", domainoperation.Running), []string{"a", "b"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			w := seeded("a", "b")
			w.operations = []domainoperation.Operation{tc.op}

			got, err := newRig(t, w).List(context.Background())

			require.NoError(t, err)
			assert.Equal(t, tc.want, idsOf(got))
		})
	}
}

func idsOf(
	spaces []domainspace.Space,
) (
	ids []string,
) {
	ids = make([]string, 0, len(spaces))
	for _, held := range spaces {
		ids = append(ids, held.ID)
	}
	return ids
}

func deleteOfB(
	state domainoperation.State,
) domainoperation.Operation {
	return operationOf("b", structure.SpaceDeleteKind, state)
}

func operationOf(
	space string,
	kind domainoperation.Kind,
	state domainoperation.State,
) domainoperation.Operation {
	return domainoperation.Operation{Kind: kind, Space: space, State: state}
}

func TestRenameTrimsTheName(t *testing.T) {
	t.Parallel()

	got, err := newRig(t, seeded("a")).Rename(context.Background(), "a", " New ")

	require.NoError(t, err)
	assert.Equal(t, "New", got.Name)
}

func TestRenameRefusesABlankName(t *testing.T) {
	t.Parallel()

	_, err := newRig(t, seeded("a")).Rename(context.Background(), "a", "  ")

	require.ErrorIs(t, err, spaceargument.ErrNameEmpty)
}

func TestRenameRefusesAnUnknownSpace(t *testing.T) {
	t.Parallel()

	_, err := newRig(t, seeded("a")).Rename(context.Background(), "zzz", "New")

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestReorderMovesAKnownSpace(t *testing.T) {
	t.Parallel()

	got, err := newRig(t, seeded("a", "b")).Reorder(context.Background(), "a", 1)

	require.NoError(t, err)
	assert.Equal(t, 1, got.Order)
}

func TestReorderRefusesAnUnknownSpace(t *testing.T) {
	t.Parallel()

	_, err := newRig(t, seeded("a", "b")).Reorder(context.Background(), "zzz", 1)

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestCreateSavesTheTrimmedSpaceRecord(t *testing.T) {
	t.Parallel()

	w := &world{}

	created, err := newRig(t, w).Create(context.Background(), "s1", "  Work  ", "/work")

	require.NoError(t, err)
	assert.Equal(t, "Work", created.Name)
	assert.Equal(t, "/work", created.Root)
	assert.Equal(t, []string{"/work"}, w.stats)
}

func TestCreateRepeatReturnsTheFirstResult(t *testing.T) {
	t.Parallel()

	rigged := newRig(t, &world{})
	first, err := rigged.Create(context.Background(), "s1", "Work", "/work")
	require.NoError(t, err)

	again, err := rigged.Create(context.Background(), "s1", "Other", "/work")

	require.NoError(t, err)
	assert.Equal(t, first, again)
}

func TestCreateRefusals(t *testing.T) {
	t.Parallel()

	unreadable := errors.New("denied")
	tests := []struct {
		name    string
		input   [2]string
		statErr error
		want    error
	}{
		{"blank name", [2]string{"  ", "/work"}, nil, spaceargument.ErrNameEmpty},
		{"relative root", [2]string{"Work", "work"}, nil, creation.ErrRootNotAbsolute},
		{"missing root", [2]string{"Work", "/work"}, fs.ErrNotExist, creation.ErrFolderNotFound},
		{"unreadable root", [2]string{"Work", "/work"}, unreadable, unreadable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			w := &world{statErr: tc.statErr}

			_, err := newRig(t, w).Create(context.Background(), "s1", tc.input[0], tc.input[1])

			require.ErrorIs(t, err, tc.want)
			assert.Zero(t, w.creates)
		})
	}
}

type world struct {
	spaces     []domainspace.Space
	operations []domainoperation.Operation
	deleted    []string
	deleteErr  error
	statErr    error
	stats      []string
	creates    int
}

func (w *world) List(
	_ context.Context,
) (
	[]domainspace.Space,
	error,
) {
	return append([]domainspace.Space(nil), w.spaces...), nil
}

func (w *world) Get(
	_ context.Context,
	id string,
) (
	domainspace.Space,
	error,
) {
	at := w.indexOf(id)
	if at < 0 {
		return domainspace.Space{}, problem.ErrNotFound
	}
	return w.spaces[at], nil
}

func (w *world) Create(
	_ context.Context,
	id string,
	name string,
	root string,
) (
	created domainspace.Space,
	err error,
) {
	w.creates++
	if at := w.indexOf(id); at >= 0 {
		return w.spaces[at], nil
	}
	created = domainspace.Space{ID: id, Name: name, Root: root, Order: len(w.spaces)}
	w.spaces = append(w.spaces, created)
	return created, nil
}

func (w *world) Rename(
	_ context.Context,
	id string,
	name string,
) (
	domainspace.Space,
	error,
) {
	return w.edit(id, func(held *domainspace.Space) { held.Name = name })
}

func (w *world) Reorder(
	_ context.Context,
	id string,
	order int,
) (
	domainspace.Space,
	error,
) {
	return w.edit(id, func(held *domainspace.Space) { held.Order = order })
}

func (w *world) SetImage(
	_ context.Context,
	id string,
) (
	domainspace.Space,
	error,
) {
	return w.edit(id, func(held *domainspace.Space) {
		held.Icon = domainspace.Icon{HasImage: true, ImageVersion: held.Icon.ImageVersion + 1}
	})
}

func (w *world) SetEmoji(
	_ context.Context,
	id string,
	emoji string,
) (
	domainspace.Space,
	error,
) {
	return w.edit(id, func(held *domainspace.Space) { held.Icon = domainspace.Icon{Emoji: emoji} })
}

func (w *world) ClearIcon(
	_ context.Context,
	id string,
) (
	domainspace.Space,
	error,
) {
	return w.edit(id, func(held *domainspace.Space) { held.Icon = domainspace.Icon{} })
}

func (w *world) Delete(
	_ context.Context,
	id string,
) error {
	w.deleted = append(w.deleted, id)
	return w.deleteErr
}

func (w *world) Snapshot(
	_ context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return w.operations, nil
}

func (w *world) Stat(
	name string,
) (
	fs.FileInfo,
	error,
) {
	w.stats = append(w.stats, name)
	return nil, w.statErr
}

func (w *world) edit(
	id string,
	change func(held *domainspace.Space),
) (
	domainspace.Space,
	error,
) {
	at := w.indexOf(id)
	if at < 0 {
		return domainspace.Space{}, problem.ErrNotFound
	}
	change(&w.spaces[at])
	return w.spaces[at], nil
}

func (w *world) indexOf(
	id string,
) int {
	for at, held := range w.spaces {
		if held.ID == id {
			return at
		}
	}
	return -1
}

type rig struct {
	reading.Reader
	spacecreate.Creator
	editing.Editor
	icon.Icons
	removal.Remover
}

func newRig(
	t *testing.T,
	w *world,
) rig {
	t.Helper()
	reads, creates, edits, icons, removes := space.New(w, w, w, w, w, w, w)
	return rig{Reader: reads, Creator: creates, Editor: edits, Icons: icons, Remover: removes}
}

func seeded(
	ids ...string,
) (
	w *world,
) {
	w = &world{}
	for at, id := range ids {
		w.spaces = append(w.spaces, domainspace.Space{ID: id, Name: id, Root: "/" + id, Order: at})
	}
	return w
}
