package terminal_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	accessterminal "github.com/char2cs/crowbar/api/internal/app/access/terminal"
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
	writer := &fakeProfileWriter{}
	profile := workbench.Profile{Name: "zsh"}

	got, err := accessterminal.NewProfileEditor(writer).Create(context.Background(), profile)

	require.NoError(t, err)
	assert.Equal(t, workbench.Profile{ID: "assigned", Name: "zsh"}, got)
	assert.Equal(t, []workbench.Profile{profile}, writer.created)
}

func TestProfileEditor_Update(t *testing.T) {
	writer := &fakeProfileWriter{}
	profile := workbench.Profile{ID: "p1", Name: "zsh"}

	got, err := accessterminal.NewProfileEditor(writer).Update(context.Background(), profile)

	require.NoError(t, err)
	assert.Equal(t, profile, got)
	assert.Equal(t, []workbench.Profile{profile}, writer.updated)
}

func TestProfileEditor_Delete(t *testing.T) {
	writer := &fakeProfileWriter{}

	err := accessterminal.NewProfileEditor(writer).Delete(context.Background(), "p1")

	require.NoError(t, err)
	assert.Equal(t, []string{"p1"}, writer.deleted)
}

func TestProfileEditor_ReturnsEngineFailure(t *testing.T) {
	editor := accessterminal.NewProfileEditor(&fakeProfileWriter{err: workbench.ErrProfileNotFound})

	_, updateErr := editor.Update(context.Background(), workbench.Profile{ID: "missing"})
	deleteErr := editor.Delete(context.Background(), "missing")

	require.ErrorIs(t, updateErr, workbench.ErrProfileNotFound)
	require.ErrorIs(t, deleteErr, workbench.ErrProfileNotFound)
}
