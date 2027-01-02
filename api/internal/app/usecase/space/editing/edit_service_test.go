package editing_test

import (
	"cmp"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/spaceargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/editing"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
)

type world struct {
	spaces []domainspace.Space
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

func (w *world) SetTheme(
	_ context.Context,
	id string,
	theme string,
) (
	domainspace.Space,
	error,
) {
	return w.edit(id, func(held *domainspace.Space) { held.Theme = theme })
}

func (w *world) OfferTheme(
	_ context.Context,
	id string,
	theme string,
) (
	domainspace.Space,
	error,
) {
	return w.edit(id, func(held *domainspace.Space) { held.Theme = cmp.Or(held.Theme, theme) })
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

func TestEveryMethodRefusesAnEmptyID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	tests := []struct {
		name string
		call func(editing.Editor) error
	}{
		{"rename", func(e editing.Editor) error { _, err := e.Rename(ctx, "", "Work"); return err }},
		{"set theme", func(e editing.Editor) error { _, err := e.SetTheme(ctx, "", "{}"); return err }},
		{"offer theme", func(e editing.Editor) error { _, err := e.OfferTheme(ctx, "", "{}"); return err }},
		{"reorder", func(e editing.Editor) error { _, err := e.Reorder(ctx, "", 1); return err }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			require.ErrorIs(t, tc.call(editing.New(seeded("a"))), spaceargument.ErrIDEmpty)
		})
	}
}

func TestRenameTrimsTheName(t *testing.T) {
	t.Parallel()

	got, err := editing.New(seeded("a")).Rename(context.Background(), "a", " New ")

	require.NoError(t, err)
	assert.Equal(t, "New", got.Name)
}

func TestRenameRefusesABlankName(t *testing.T) {
	t.Parallel()

	_, err := editing.New(seeded("a")).Rename(context.Background(), "a", "  ")

	require.ErrorIs(t, err, spaceargument.ErrNameEmpty)
}

func TestRenameRefusesAnUnknownSpace(t *testing.T) {
	t.Parallel()

	_, err := editing.New(seeded("a")).Rename(context.Background(), "zzz", "New")

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestReorderMovesAKnownSpace(t *testing.T) {
	t.Parallel()

	got, err := editing.New(seeded("a", "b")).Reorder(context.Background(), "a", 1)

	require.NoError(t, err)
	assert.Equal(t, 1, got.Order)
}

func TestReorderRefusesAnUnknownSpace(t *testing.T) {
	t.Parallel()

	_, err := editing.New(seeded("a", "b")).Reorder(context.Background(), "zzz", 1)

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestAThemeIsKeptAsGivenAndAnOfferedOneOnlyWhereThereIsNone(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	editor := editing.New(seeded("a"))

	first, err := editor.OfferTheme(ctx, "a", `{"opacity":1}`)
	require.NoError(t, err)
	second, err := editor.OfferTheme(ctx, "a", `{}`)
	require.NoError(t, err)
	set, err := editor.SetTheme(ctx, "a", `{}`)
	require.NoError(t, err)

	assert.Equal(t, []string{`{"opacity":1}`, `{"opacity":1}`, `{}`}, []string{first.Theme, second.Theme, set.Theme})
}

func TestAThemeIsRefusedForAnUnknownSpaceOrADamagedText(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	editor := editing.New(seeded("a"))

	_, unknown := editor.SetTheme(ctx, "zzz", `{}`)
	_, unoffered := editor.OfferTheme(ctx, "zzz", `{}`)
	_, damaged := editor.SetTheme(ctx, "a", `{`)

	assert.Equal(t, problem.NotFound, problem.CodeOf(unknown))
	assert.Equal(t, problem.NotFound, problem.CodeOf(unoffered))
	require.ErrorIs(t, damaged, spaceargument.ErrThemeMalformed)
}
