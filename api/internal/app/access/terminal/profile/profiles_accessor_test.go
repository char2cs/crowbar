package profile_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	terminalprofile "github.com/char2cs/crowbar/api/internal/app/access/terminal/profile"
	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

var errStore = errors.New("store failed")

type fakeProfileReader struct {
	profiles []terminal.Profile
	err      error
}

func (r fakeProfileReader) ListProfiles(
	_ context.Context,
) (
	[]terminal.Profile,
	error,
) {
	return r.profiles, r.err
}

func (r fakeProfileReader) GetProfile(
	_ context.Context,
	id string,
) (
	terminal.Profile,
	error,
) {
	if r.err != nil {
		return terminal.Profile{}, r.err
	}
	for _, profile := range r.profiles {
		if profile.ID == id {
			return profile, nil
		}
	}
	return terminal.Profile{}, terminal.ErrProfileNotFound
}

func TestProfiles_List(t *testing.T) {
	stored := []terminal.Profile{{ID: "p1", Name: "zsh"}}
	tests := []struct {
		name    string
		reader  fakeProfileReader
		want    []terminalview.ProfileView
		wantErr error
	}{
		{
			name:   "maps the engine's profiles to views",
			reader: fakeProfileReader{profiles: stored},
			want:   []terminalview.ProfileView{{ID: "p1", Name: "zsh"}},
		},
		{name: "store failure is returned", reader: fakeProfileReader{err: errStore}, wantErr: errStore},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := terminalprofile.NewProfiles(tt.reader).List(context.Background())

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestProfiles_Profile(t *testing.T) {
	stored := []terminal.Profile{{ID: "p1", Name: "zsh", StartupCommands: []string{"clear"}}}
	tests := []struct {
		name    string
		reader  fakeProfileReader
		id      string
		want    terminalview.ProfileView
		wantErr error
	}{
		{
			name:   "returns the profile with the id",
			reader: fakeProfileReader{profiles: stored},
			id:     "p1",
			want:   terminalview.ProfileView{ID: "p1", Name: "zsh", StartupCommands: []string{"clear"}},
		},
		{name: "store failure is returned", reader: fakeProfileReader{err: errStore}, id: "p1", wantErr: errStore},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := terminalprofile.NewProfiles(tt.reader).Profile(context.Background(), tt.id)

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestProfiles_ProfileMissingIsNotFound(t *testing.T) {
	reader := fakeProfileReader{profiles: []terminal.Profile{{ID: "p1"}}}

	_, err := terminalprofile.NewProfiles(reader).Profile(context.Background(), "absent")

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestProfileViewMapping(t *testing.T) {
	full := terminal.Profile{
		ID:               "p1",
		Name:             "zsh",
		Shell:            "/bin/zsh",
		StartupDirectory: "/work",
		StartupCommands:  []string{"clear"},
		Icon:             "terminal",
		Color:            "#ff0000",
	}
	tests := []struct {
		name   string
		stored []terminal.Profile
		want   []terminalview.ProfileView
	}{
		{
			name:   "every field is copied",
			stored: []terminal.Profile{full},
			want: []terminalview.ProfileView{{
				ID:               "p1",
				Name:             "zsh",
				Shell:            "/bin/zsh",
				StartupDirectory: "/work",
				StartupCommands:  []string{"clear"},
				Icon:             "terminal",
				Color:            "#ff0000",
			}},
		},
		{
			name:   "empty list maps to an empty slice",
			stored: nil,
			want:   []terminalview.ProfileView{},
		},
		{
			name:   "keeps the engine's order",
			stored: []terminal.Profile{{ID: "b", Name: "bash"}, {ID: "a", Name: "zsh"}},
			want:   []terminalview.ProfileView{{ID: "b", Name: "bash"}, {ID: "a", Name: "zsh"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := terminalprofile.NewProfiles(fakeProfileReader{profiles: tt.stored}).List(context.Background())

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestProfileViewCopiesStartupCommands(t *testing.T) {
	stored := []terminal.Profile{{ID: "p1", StartupCommands: []string{"clear"}}}
	profiles := terminalprofile.NewProfiles(fakeProfileReader{profiles: stored})

	got, err := profiles.Profile(context.Background(), "p1")
	require.NoError(t, err)
	stored[0].StartupCommands[0] = "exit"

	assert.Equal(t, []string{"clear"}, got.StartupCommands)
}
