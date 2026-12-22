package terminal_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func createProfiled(
	t *testing.T,
	engine *terminal.Engine,
	startup string,
) string {
	t.Helper()
	profile, err := engine.CreateProfile(context.Background(), terminal.Profile{
		Name:            "profiled",
		Shell:           "/bin/sh",
		StartupCommands: []string{startup},
	})
	require.NoError(t, err)
	id, err := engine.Create(context.Background(), domainterminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), profile.ID)
	require.NoError(t, err)
	return id
}

func TestEngine_ProfileCRUD(t *testing.T) {
	ctx := context.Background()
	engine := newEngine(t)

	created, err := engine.CreateProfile(ctx, terminal.Profile{
		Name:             "Build",
		Shell:            "/bin/zsh",
		StartupDirectory: "/work",
		StartupCommands:  []string{"make"},
		Icon:             "hammer",
		Color:            "red",
	})
	require.NoError(t, err)
	require.NotEmpty(t, created.ID)

	got, err := engine.GetProfile(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, created, got)

	created.Name = "Renamed"
	updated, err := engine.UpdateProfile(ctx, created)
	require.NoError(t, err)
	assert.Equal(t, "Renamed", updated.Name)

	listed, err := engine.ListProfiles(ctx)
	require.NoError(t, err)
	assert.Equal(t, []terminal.Profile{updated}, listed)

	require.NoError(t, engine.DeleteProfile(ctx, created.ID))
	_, err = engine.GetProfile(ctx, created.ID)
	require.ErrorIs(t, err, terminal.ErrProfileNotFound)
}

func TestEngine_UpdateProfileRequiresID(t *testing.T) {
	engine := newEngine(t)

	_, err := engine.UpdateProfile(context.Background(), terminal.Profile{Name: "orphan"})

	require.ErrorIs(t, err, terminal.ErrProfileIDMissing)
}

func TestEngine_CreateProfileHonoursExplicitID(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		wantStored int
		wantSameID bool
	}{
		{name: "explicit id upserts", id: "fixed-id", wantStored: 1, wantSameID: true},
		{name: "no id generates one each time", id: "", wantStored: 2, wantSameID: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := newEngine(t)
			ctx := context.Background()

			created, err := engine.CreateProfile(ctx, terminal.Profile{ID: tt.id, Name: "first"})
			require.NoError(t, err)
			again, err := engine.CreateProfile(ctx, terminal.Profile{ID: tt.id, Name: "second"})
			require.NoError(t, err)
			listed, err := engine.ListProfiles(ctx)
			require.NoError(t, err)

			assert.NotEmpty(t, created.ID)
			assert.Equal(t, tt.wantSameID, created.ID == again.ID)
			assert.Len(t, listed, tt.wantStored)
		})
	}
}

func TestEngine_ValidationMessagesAreBare(t *testing.T) {
	ctx := context.Background()
	engine := newEngine(t)
	_, getErr := engine.GetProfile(ctx, "missing")
	_, updateErr := engine.UpdateProfile(ctx, terminal.Profile{Name: "orphan"})
	themeErr := engine.SetHostTheme(ctx, terminal.Theme{Background: "red"})

	assert.Contains(t, getErr.Error(), "profile not found: missing")
	assert.NotContains(t, getErr.Error(), "terminal: profile not found")
	assert.Contains(t, updateErr.Error(), "profile id is required")
	assert.NotContains(t, updateErr.Error(), "terminal profile id")
	assert.Equal(t, `theme requires at least one parseable colour ("#rgb", "#rrggbb" or "#rrggbbaa")`, themeErr.Error())
}
