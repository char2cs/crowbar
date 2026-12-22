package importworld

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/locale"
)

type spaceView struct {
	world *World
}

func (v spaceView) List() []locale.Space {
	return v.world.Spaces
}

func (w *World) List(spaceID string) (
	listed []store.Entry,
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
	stored store.Entry,
	err error,
) {
	if w.folders[spaceID] == nil {
		w.folders[spaceID] = map[string]store.Entry{}
	}
	current, found := w.folders[spaceID][spec.Key]
	if rev != 0 && rev != current.Rev {
		return store.Entry{}, w.Boom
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

func (v spaceView) Get(id string) (
	found locale.Space,
	err error,
) {
	for _, candidate := range v.world.Spaces {
		if candidate.ID == id {
			return candidate, nil
		}
	}
	return locale.Space{}, fmt.Errorf("no space %s", id)
}

func (w *World) Get(key string) (stored store.Entry) {
	return w.folders[Space][key]
}

func (w *World) Keys() (keys []string) {
	for key := range w.folders[Space] {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
