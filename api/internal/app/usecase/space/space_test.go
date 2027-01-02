package space_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/space"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
)

type world struct {
	spaces  []domainspace.Space
	deleted []string
}

func (w *world) List(
	context.Context,
) (
	[]domainspace.Space,
	error,
) {
	return w.spaces, nil
}

func (w *world) Get(
	context.Context,
	string,
) (
	domainspace.Space,
	error,
) {
	return domainspace.Space{ID: "a"}, nil
}

func (w *world) Create(
	_ context.Context,
	id string,
	name string,
	root string,
	_ string,
) (
	domainspace.Space,
	error,
) {
	return domainspace.Space{ID: id, Name: name, Root: root}, nil
}

func (w *world) Rename(
	_ context.Context,
	id string,
	name string,
) (
	domainspace.Space,
	error,
) {
	return domainspace.Space{ID: id, Name: name}, nil
}

func (w *world) SetTheme(
	_ context.Context,
	id string,
	theme string,
) (
	domainspace.Space,
	error,
) {
	return domainspace.Space{ID: id, Theme: theme}, nil
}

func (w *world) OfferTheme(
	_ context.Context,
	id string,
	theme string,
) (
	domainspace.Space,
	error,
) {
	return domainspace.Space{ID: id, Theme: theme}, nil
}

func (w *world) Reorder(
	_ context.Context,
	id string,
	order int,
) (
	domainspace.Space,
	error,
) {
	return domainspace.Space{ID: id, Order: order}, nil
}

func (w *world) SetImage(
	_ context.Context,
	id string,
) (
	domainspace.Space,
	error,
) {
	return domainspace.Space{ID: id}, nil
}

func (w *world) SetEmoji(
	_ context.Context,
	id string,
	_ string,
) (
	domainspace.Space,
	error,
) {
	return domainspace.Space{ID: id}, nil
}

func (w *world) ClearIcon(
	_ context.Context,
	id string,
) (
	domainspace.Space,
	error,
) {
	return domainspace.Space{ID: id}, nil
}

func (w *world) Delete(
	_ context.Context,
	id string,
) error {
	w.deleted = append(w.deleted, id)
	return nil
}

func (w *world) Snapshot(
	context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return nil, nil
}

func (w *world) Resolve(
	path string,
) (
	resolved string,
	err error,
) {
	return path, nil
}

func TestNewEveryRoleReachesItsPort(t *testing.T) {
	t.Parallel()
	w := &world{}
	cases := space.New(w, w, w, w, w, w, w)
	ctx := context.Background()

	_, getErr := cases.Reader.Get(ctx, "a")
	created, createErr := cases.Creator.Create(ctx, "s1", "Work", "/work", "")
	renamed, renameErr := cases.Editor.Rename(ctx, "a", "New")
	_, iconErr := cases.Icons.SetEmoji(ctx, "a", "x")
	removeErr := cases.Remover.Delete(ctx, "a")

	require.NoError(t, getErr)
	require.NoError(t, createErr)
	require.NoError(t, renameErr)
	require.NoError(t, iconErr)
	require.NoError(t, removeErr)
	assert.Equal(t, "Work", created.Name)
	assert.Equal(t, "New", renamed.Name)
	assert.Equal(t, []string{"a"}, w.deleted)
}
