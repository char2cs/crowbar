package terminal_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	accessterminal "github.com/char2cs/crowbar/api/internal/app/access/terminal"
	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

var errStore = errors.New("store failed")

type fakeProfileReader struct {
	profiles []workbench.Profile
	err      error
}

func (r fakeProfileReader) ListProfiles(
	_ context.Context,
) (
	[]workbench.Profile,
	error,
) {
	return r.profiles, r.err
}

func (r fakeProfileReader) GetProfile(
	_ context.Context,
	id string,
) (
	workbench.Profile,
	error,
) {
	if r.err != nil {
		return workbench.Profile{}, r.err
	}
	for _, profile := range r.profiles {
		if profile.ID == id {
			return profile, nil
		}
	}
	return workbench.Profile{}, workbench.ErrProfileNotFound
}

func TestProfiles_List(t *testing.T) {
	stored := []workbench.Profile{{ID: "p1", Name: "zsh"}}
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
			got, err := accessterminal.NewProfiles(tt.reader).List(context.Background())

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestProfiles_Profile(t *testing.T) {
	stored := []workbench.Profile{{ID: "p1", Name: "zsh", StartupCommands: []string{"clear"}}}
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
			got, err := accessterminal.NewProfiles(tt.reader).Profile(context.Background(), tt.id)

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestProfiles_ProfileMissingIsNotFound(t *testing.T) {
	reader := fakeProfileReader{profiles: []workbench.Profile{{ID: "p1"}}}

	_, err := accessterminal.NewProfiles(reader).Profile(context.Background(), "absent")

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}
