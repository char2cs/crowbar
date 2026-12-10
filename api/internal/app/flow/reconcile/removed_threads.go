package reconcile

import (
	"slices"
	"sync"
)

type removedThreads struct {
	mu       sync.Mutex
	byFolder map[string][]string
}

func newRemovedThreads() *removedThreads {
	return &removedThreads{byFolder: map[string][]string{}}
}

func (d *removedThreads) note(
	folder string,
	thread string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if slices.Contains(d.byFolder[folder], thread) {
		return
	}
	d.byFolder[folder] = append(d.byFolder[folder], thread)
}

func (d *removedThreads) take(
	folder string,
) (
	threads []string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	threads = d.byFolder[folder]
	delete(d.byFolder, folder)
	return threads
}
