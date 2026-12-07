package process

func (r *Runner) Waiting() (waiting int) {
	r.slots.mu.Lock()
	defer r.slots.mu.Unlock()
	return len(r.slots.queue)
}
