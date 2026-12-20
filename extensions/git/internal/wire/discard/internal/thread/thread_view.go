package thread

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
	domainthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type threadView struct {
	Source Source
}

func (t threadView) List(folder string) (
	listed []tree.Thread,
	err error,
) {
	found, err := t.Source.List(folder)
	if err != nil {
		return nil, err
	}
	for _, thread := range found {
		listed = append(listed, tree.Thread{ID: thread.ID, Running: thread.State == domainthread.StateRunning})
	}
	return listed, nil
}

func (t threadView) Delete(id string) error {
	return t.Source.Delete(id)
}
