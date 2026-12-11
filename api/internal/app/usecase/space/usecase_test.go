package space_test

import (
	"context"
	"io/fs"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/space"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
)

type world struct {
	spaces     []domainspace.Space
	operations []domainoperation.Operation
	deleted    []string
	deleteErr  error
	statErr    error
	stats      []string
	creates    int
}

func (w *world) List(
	_ context.Context,
) (
	[]domainspace.Space,
	error,
) {
	return append([]domainspace.Space(nil), w.spaces...), nil
}

func (w *world) Get(
	_ context.Context,
	id string,
) (
	domainspace.Space,
	error,
) {
	at := w.indexOf(id)
	if at < 0 {
		return domainspace.Space{}, problem.ErrNotFound
	}
	return w.spaces[at], nil
}

func (w *world) Create(
	_ context.Context,
	id string,
	name string,
	root string,
) (
	created domainspace.Space,
	err error,
) {
	w.creates++
	if at := w.indexOf(id); at >= 0 {
		return w.spaces[at], nil
	}
	created = domainspace.Space{ID: id, Name: name, Root: root, Order: len(w.spaces)}
	w.spaces = append(w.spaces, created)
	return created, nil
}

func (w *world) Rename(
	_ context.Context,
	id string,
	name string,
) (
	domainspace.Space,
	error,
) {
	return w.edit(id, func(held *domainspace.Space) { held.Name = name })
}

func (w *world) Reorder(
	_ context.Context,
	id string,
	order int,
) (
	domainspace.Space,
	error,
) {
	return w.edit(id, func(held *domainspace.Space) { held.Order = order })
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

func (w *world) Delete(
	_ context.Context,
	id string,
) error {
	w.deleted = append(w.deleted, id)
	return w.deleteErr
}

func (w *world) Snapshot(
	_ context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return w.operations, nil
}

func (w *world) Stat(
	name string,
) (
	fs.FileInfo,
	error,
) {
	w.stats = append(w.stats, name)
	return nil, w.statErr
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

type rig struct {
	space.Reader
	space.Creator
	space.Editor
	space.Icons
	space.Remover
}

func newRig(
	t *testing.T,
	w *world,
) rig {
	t.Helper()
	reads, creates, edits, icons, removes := space.New(w, w, w, w, w, w, w)
	return rig{Reader: reads, Creator: creates, Editor: edits, Icons: icons, Remover: removes}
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
