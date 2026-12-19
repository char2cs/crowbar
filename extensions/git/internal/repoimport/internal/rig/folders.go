package rig

import (
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
)

type spaceView struct {
	world *World
}

func (v spaceView) List() []locale.Space {
	return v.world.Spaces
}

func (w *World) List(spaceID string) (
	listed []store.Stored,
	err error,
) {
	if w.ListErr != nil {
		return nil, w.ListErr
	}
	for _, stored := range w.folders[spaceID] {
		listed = append(listed, stored)
	}
	return listed, nil
}

func (w *World) Upsert(
	spaceID string,
	spec record.Spec,
	rev uint64,
) (
	stored store.Stored,
	err error,
) {
	if w.folders[spaceID] == nil {
		w.folders[spaceID] = map[string]store.Stored{}
	}
	current, found := w.folders[spaceID][spec.Key]
	if rev != 0 && rev != current.Rev {
		return store.Stored{}, w.Boom
	}
	if !found {
		w.issued++
		current.ID = fmt.Sprintf("id-%d", w.issued)
	}
	current.Rev++
	current.Spec = spec
	w.folders[spaceID][spec.Key] = current
	return current, nil
}

func (w *World) AllocatePath(
	spaceID string,
	hint string,
) (
	path string,
	err error,
) {
	path = filepath.Join("/home/u/.crowbar/spaces", spaceID, "git", hint+".1")
	w.allocated = append(w.allocated, path)
	return path, nil
}

func (w *World) Create(
	spaceID string,
	folderKey string,
) (
	id string,
	err error,
) {
	if w.ThreadErr != nil {
		return "", w.ThreadErr
	}
	w.Threads = append(w.Threads, folderKey)
	return fmt.Sprintf("thread-%d", len(w.Threads)), nil
}

type threadView struct {
	world *World
}

func (v threadView) Create(
	space string,
	folderKey string,
) (
	id string,
	err error,
) {
	return v.world.Create(space, folderKey)
}

func (v threadView) List(folderKey string) (
	ids []string,
	err error,
) {
	w := v.world
	if w.ThreadListErr != nil {
		return nil, w.ThreadListErr
	}
	for i, placed := range w.Threads {
		if placed == folderKey {
			ids = append(ids, fmt.Sprintf("thread-%d", i+1))
		}
	}
	return ids, nil
}
