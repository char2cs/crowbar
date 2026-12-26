package thread

import (
	state "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	store "github.com/char2cs/crowbar/extensions/git/internal/repoimport/store"
)

type threadView struct {
	Source Source
}

func (t threadView) Create(
	space string,
	folder string,
) (
	id string,
	err error,
) {
	return t.Source.Create(state.Spec{SpaceID: space, Folder: folder})
}

func (t threadView) List(folder string) (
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

func New(
	source Source,
) store.Threads {
	return threadView{
		Source: source,
	}
}
