package rig

import (
	"fmt"
)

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
