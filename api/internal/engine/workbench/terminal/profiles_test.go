package terminal_test

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

const backgroundReportLen = 23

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
	id, err := engine.Create(context.Background(), terminal.Owner{SpaceID: spaceFixtureID}, t.TempDir(), profile.ID)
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

func pushThemes(
	engine *terminal.Engine,
	pushes []terminal.Theme,
) (
	err error,
) {
	for _, push := range pushes {
		err = engine.SetHostTheme(context.Background(), push)
	}
	return err
}

func TestEngine_SetHostTheme(t *testing.T) {
	tests := []struct {
		name   string
		pushes []terminal.Theme
		want   terminal.Theme
	}{
		{
			name:   "both colours",
			pushes: []terminal.Theme{{Background: "#faf9f5", Foreground: "#141414"}},
			want:   terminal.Theme{Background: "#faf9f5", Foreground: "#141414"},
		},
		{
			name: "partial push keeps the other colour",
			pushes: []terminal.Theme{
				{Background: "#faf9f5", Foreground: "#141414"},
				{Background: "#1e1e1e", Foreground: "nonsense"},
			},
			want: terminal.Theme{Background: "#1e1e1e", Foreground: "#141414"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := newEngine(t)

			err := pushThemes(engine, tt.pushes)

			require.NoError(t, err)
			got, err := engine.HostTheme(context.Background())
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func closeOnExit(
	exits chan<- struct{},
) func(code int, screen string) {
	return func(
		_ int,
		_ string,
	) {
		close(exits)
	}
}

func TestEngine_SetHostThemeRejectsUnparseable(t *testing.T) {
	engine := newEngine(t)

	err := engine.SetHostTheme(context.Background(), terminal.Theme{Background: "red"})

	require.ErrorIs(t, err, terminal.ErrThemeUnparseable)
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

func queryBackgroundScript(
	outPath string,
) []string {
	query := "\x1b]11;?\x07"
	return []string{
		"/bin/sh", "-c",
		"stty raw -echo; printf %s '" + query + "'; head -c " + strconv.Itoa(backgroundReportLen) + " > " + outPath,
	}
}

func TestEngine_CommandSessionAnswersBackgroundQueryWithHostTheme(t *testing.T) {
	tests := []struct {
		name   string
		pushes []terminal.Theme
		want   string
	}{
		{
			name:   "host theme at birth",
			pushes: []terminal.Theme{{Background: "#faf9f5", Foreground: "#141414"}},
			want:   "fafa/f9f9/f5f5",
		},
		{
			name: "last push wins",
			pushes: []terminal.Theme{
				{Background: "#abcdef", Foreground: "#123456"},
				{Background: "#1e1e1e", Foreground: "#ffffff"},
			},
			want: "1e1e/1e1e/1e1e",
		},
		{name: "no theme keeps emulator default", want: "rgb:0000/0000/0000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := newEngine(t)
			require.NoError(t, pushThemes(engine, tt.pushes))
			out := filepath.Join(t.TempDir(), "reply")
			exits := make(chan struct{})

			_, err := engine.CreateCommand(
				context.Background(), spaceFixtureID, t.TempDir(), queryBackgroundScript(out), os.Environ(),
				closeOnExit(exits),
			)
			require.NoError(t, err)
			<-exits

			reply, readErr := os.ReadFile(out)
			require.NoError(t, readErr)
			assert.Contains(t, string(reply), tt.want)
		})
	}
}
