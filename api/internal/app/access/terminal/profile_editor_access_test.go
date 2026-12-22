package terminal_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	accessterminal "github.com/char2cs/crowbar/api/internal/app/access/terminal"
	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type fakeProfileWriter struct {
	created []workbench.Profile
	updated []workbench.Profile
	deleted []string
	err     error
}

func (w *fakeProfileWriter) CreateProfile(
	_ context.Context,
	profile workbench.Profile,
) (
	workbench.Profile,
	error,
) {
	w.created = append(w.created, profile)
	profile.ID = "assigned"
	return profile, w.err
}

func (w *fakeProfileWriter) UpdateProfile(
	_ context.Context,
	profile workbench.Profile,
) (
	workbench.Profile,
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
		want workbench.Profile
	}{
		{
			name: "every field maps to the workbench profile",
			view: terminalview.ProfileView{Name: "zsh", Shell: "/bin/zsh", StartupDirectory: "/work", StartupCommands: []string{"clear"}, Icon: "terminal", Color: "#ff0000"},
			want: workbench.Profile{Name: "zsh", Shell: "/bin/zsh", StartupDirectory: "/work", StartupCommands: []string{"clear"}, Icon: "terminal", Color: "#ff0000"},
		},
		{
			name: "an explicit id is passed through to the engine upsert",
			view: terminalview.ProfileView{ID: "chosen", Name: "bash"},
			want: workbench.Profile{ID: "chosen", Name: "bash"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writer := &fakeProfileWriter{}

			got, err := accessterminal.NewProfileEditor(writer).Create(context.Background(), tt.view)

			require.NoError(t, err)
			assert.Equal(t, "assigned", got.ID)
			assert.Equal(t, tt.view.Name, got.Name)
			assert.Equal(t, []workbench.Profile{tt.want}, writer.created)
		})
	}
}

func TestProfileEditor_Update(t *testing.T) {
	writer := &fakeProfileWriter{}
	view := terminalview.ProfileView{ID: "p1", Name: "zsh", Shell: "/bin/zsh"}

	got, err := accessterminal.NewProfileEditor(writer).Update(context.Background(), view)

	require.NoError(t, err)
	assert.Equal(t, view, got)
	assert.Equal(t, []workbench.Profile{{ID: "p1", Name: "zsh", Shell: "/bin/zsh"}}, writer.updated)
}

func TestProfileEditor_Delete(t *testing.T) {
	writer := &fakeProfileWriter{}

	err := accessterminal.NewProfileEditor(writer).Delete(context.Background(), "p1")

	require.NoError(t, err)
	assert.Equal(t, []string{"p1"}, writer.deleted)
}

func TestProfileEditor_ReturnsEngineFailure(t *testing.T) {
	editor := accessterminal.NewProfileEditor(&fakeProfileWriter{err: workbench.ErrProfileNotFound})

	_, createErr := editor.Create(context.Background(), terminalview.ProfileView{Name: "x"})
	_, updateErr := editor.Update(context.Background(), terminalview.ProfileView{ID: "missing"})
	deleteErr := editor.Delete(context.Background(), "missing")

	require.ErrorIs(t, createErr, workbench.ErrProfileNotFound)
	require.ErrorIs(t, updateErr, workbench.ErrProfileNotFound)
	require.ErrorIs(t, deleteErr, workbench.ErrProfileNotFound)
}
