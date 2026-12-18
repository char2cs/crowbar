package fault

type Faults struct {
	queued map[CallName][]Error
}

func NewFaults() *Faults {
	return &Faults{queued: map[CallName][]Error{}}
}

func (f *Faults) Inject(
	call CallName,
	failure Error,
	times int,
) {
	for range times {
		f.queued[call] = append(f.queued[call], failure)
	}
}

func (f *Faults) Trip(call CallName) error {
	queue := f.queued[call]
	if len(queue) == 0 {
		return nil
	}
	f.queued[call] = queue[1:]
	return queue[0]
}
