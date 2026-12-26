package profile_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	terminalprofile "github.com/char2cs/crowbar/api/internal/app/access/terminal/profile"
	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type fakeProfileWriter struct {
	created []terminal.Profile
	updated []terminal.Profile
	deleted []string
	err     error
}

func (w *fakeProfileWriter) CreateProfile(
	_ context.Context,
	profile terminal.Profile,
) (
	terminal.Profile,
	error,
) {
	w.created = append(w.created, profile)
	profile.ID = "assigned"
	return profile, w.err
}

func (w *fakeProfileWriter) UpdateProfile(
	_ context.Context,
	profile terminal.Profile,
) (
	terminal.Profile,
	error,
) {
	w.updated = append(w.updated, profile)
	return profile, w.err
}

func (w *fakeProfileWriter) DeleteProfile(
	_ context.Context,
	id string,
) error {
	w.deleted = append(w.deleted, id)
	return w.err
}

func TestProfileEditor_Create(t *testing.T) {
	tests := []struct {
		name string
		view terminalview.ProfileView
		want terminal.Profile
	}{
		{
			name: "every field maps to the workbench profile",
			view: terminalview.ProfileView{Name: "zsh", Shell: "/bin/zsh", StartupDirectory: "/work", StartupCommands: []string{"clear"}, Icon: "terminal", Color: "#ff0000"},
			want: terminal.Profile{Name: "zsh", Shell: "/bin/zsh", StartupDirectory: "/work", StartupCommands: []string{"clear"}, Icon: "terminal", Color: "#ff0000"},
		},
		{
			name: "an explicit id is passed through to the engine upsert",
			view: terminalview.ProfileView{ID: "chosen", Name: "bash"},
			want: terminal.Profile{ID: "chosen", Name: "bash"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writer := &fakeProfileWriter{}

			got, err := terminalprofile.NewEditor(writer).Create(context.Background(), tt.view)

			require.NoError(t, err)
			assert.Equal(t, "assigned", got.ID)
			assert.Equal(t, tt.view.Name, got.Name)
			assert.Equal(t, []terminal.Profile{tt.want}, writer.created)
		})
	}
}

func TestProfileEditor_Update(t *testing.T) {
	writer := &fakeProfileWriter{}
	view := terminalview.ProfileView{ID: "p1", Name: "zsh", Shell: "/bin/zsh"}

	got, err := terminalprofile.NewEditor(writer).Update(context.Background(), view)

	require.NoError(t, err)
	assert.Equal(t, view, got)
	assert.Equal(t, []terminal.Profile{{ID: "p1", Name: "zsh", Shell: "/bin/zsh"}}, writer.updated)
}

func TestProfileEditor_Delete(t *testing.T) {
	writer := &fakeProfileWriter{}

	err := terminalprofile.NewEditor(writer).Delete(context.Background(), "p1")

	require.NoError(t, err)
	assert.Equal(t, []string{"p1"}, writer.deleted)
}

func TestProfileEditor_ReturnsEngineFailure(t *testing.T) {
	editor := terminalprofile.NewEditor(&fakeProfileWriter{err: terminal.ErrProfileNotFound})

	_, createErr := editor.Create(context.Background(), terminalview.ProfileView{Name: "x"})
	_, updateErr := editor.Update(context.Background(), terminalview.ProfileView{ID: "missing"})
	deleteErr := editor.Delete(context.Background(), "missing")

	require.ErrorIs(t, createErr, terminal.ErrProfileNotFound)
	require.ErrorIs(t, updateErr, terminal.ErrProfileNotFound)
	require.ErrorIs(t, deleteErr, terminal.ErrProfileNotFound)
}
