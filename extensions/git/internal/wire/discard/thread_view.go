package discard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type threadView struct {
	source Threads
}

func (t threadView) List(folder string) (
	listed []tree.Thread,
	err error,
) {
	found, err := t.source.List(folder)
	if err != nil {
		return nil, err
	}
	for _, thread := range found {
		listed = append(listed, tree.Thread{ID: thread.ID, Running: thread.State == hostthread.StateRunning})
	}
	return listed, nil
}

func (t threadView) Delete(id string) error {
	return t.source.Delete(id)
}
