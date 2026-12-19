package thread

import (
	domainthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type ThreadView struct {
	Source Threads
}

func (t ThreadView) Create(
	space string,
	folder string,
) (
	id string,
	err error,
) {
	return t.Source.Create(domainthread.Spec{SpaceID: space, Folder: folder})
}

func (t ThreadView) List(folder string) (
	ids []string,
	err error,
) {
	listed, err := t.Source.List(folder)
	if err != nil {
		return nil, err
	}
	for _, thread := range listed {
		ids = append(ids, thread.ID)
	}
	return ids, nil
}
