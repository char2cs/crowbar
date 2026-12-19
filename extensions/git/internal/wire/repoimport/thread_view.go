package repoimport

import (
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type threadView struct {
	source Threads
}

func (t threadView) Create(
	space string,
	folder string,
) (
	id string,
	err error,
) {
	return t.source.Create(hostthread.Spec{SpaceID: space, Folder: folder})
}

func (t threadView) List(folder string) (
	ids []string,
	err error,
) {
	listed, err := t.source.List(folder)
	if err != nil {
		return nil, err
	}
	for _, thread := range listed {
		ids = append(ids, thread.ID)
	}
	return ids, nil
}
