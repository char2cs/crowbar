package importworld

import (
	"fmt"

	importstore "github.com/char2cs/crowbar/extensions/git/internal/repoimport/store"
)

type threadView struct {
	world *World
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

func (w *World) ThreadSource() importstore.Threads {
	return threadView{world: w}
}
