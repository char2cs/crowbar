package icon_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/spaceargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
)

type world struct {
	spaces []domainspace.Space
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
		call func(icon.Icon) error
	}{
		{"set image", func(i icon.Icon) error { _, err := i.SetImage(ctx, ""); return err }},
		{"set emoji", func(i icon.Icon) error { _, err := i.SetEmoji(ctx, "", "x"); return err }},
		{"clear icon", func(i icon.Icon) error { _, err := i.ClearIcon(ctx, ""); return err }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			require.ErrorIs(t, tc.call(icon.New(seeded("a"))), spaceargument.ErrIDEmpty)
		})
	}
}

func TestSetImageBumpsTheImageVersion(t *testing.T) {
	t.Parallel()

	got, err := icon.New(seeded("a")).SetImage(context.Background(), "a")

	require.NoError(t, err)
	assert.Equal(t, domainspace.Icon{HasImage: true, ImageVersion: 1}, got.Icon)
}

func TestSetEmojiStoresTheEmoji(t *testing.T) {
	t.Parallel()

	got, err := icon.New(seeded("a")).SetEmoji(context.Background(), "a", "x")

	require.NoError(t, err)
	assert.Equal(t, domainspace.Icon{Emoji: "x"}, got.Icon)
}

func TestClearIconDropsTheIcon(t *testing.T) {
	t.Parallel()

	rigged := icon.New(seeded("a"))
	_, err := rigged.SetEmoji(context.Background(), "a", "x")
	require.NoError(t, err)

	got, err := rigged.ClearIcon(context.Background(), "a")

	require.NoError(t, err)
	assert.Equal(t, domainspace.Icon{}, got.Icon)
}

func TestIconsRefuseAnUnknownSpace(t *testing.T) {
	t.Parallel()

	rigged := icon.New(seeded("a"))
	_, image := rigged.SetImage(context.Background(), "zzz")
	_, emoji := rigged.SetEmoji(context.Background(), "zzz", "x")
	_, cleared := rigged.ClearIcon(context.Background(), "zzz")

	assert.Equal(t, problem.NotFound, problem.CodeOf(image))
	assert.Equal(t, problem.NotFound, problem.CodeOf(emoji))
	assert.Equal(t, problem.NotFound, problem.CodeOf(cleared))
}
