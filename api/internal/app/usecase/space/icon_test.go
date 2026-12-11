package space_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
)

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
