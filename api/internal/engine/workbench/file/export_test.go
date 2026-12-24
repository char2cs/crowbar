package file

func (e *Engine) HoldPath(
	path string,
) (
	release func(),
) {
	return e.writes.Lock(path)
}

func (e *Engine) HoldTree() (
	release func(),
) {
	e.tree.RLock()
	return e.tree.RUnlock
}

func (e *Engine) Saving() bool {
	if !e.tree.TryLock() {
		return true
	}
	e.tree.Unlock()
	return false
}

func (e *Engine) Moving() bool {
	if !e.tree.TryRLock() {
		return true
	}
	e.tree.RUnlock()
	return false
}
