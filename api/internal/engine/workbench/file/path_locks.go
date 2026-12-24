package file

import "sync"

type pathLocks struct {
	byPath sync.Map
}

func (l *pathLocks) hold(
	path string,
) (
	release func(),
) {
	found, _ := l.byPath.LoadOrStore(path, &sync.Mutex{})
	lock, _ := found.(*sync.Mutex)
	lock.Lock()
	return lock.Unlock
}
