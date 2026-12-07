package schedule

func (t *Timers) Open(
	space string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, already := t.open[space]; already {
		return
	}
	t.open[space] = struct{}{}
	now := t.clock.Now()
	for extension, entries := range t.entries {
		for _, entry := range entries {
			t.arm(extension, entry, space, now)
		}
	}
	t.wake()
}

func (t *Timers) Close(
	space string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.open, space)
	for key := range t.due {
		if key.space == space {
			delete(t.due, key)
		}
	}
	t.wake()
}
