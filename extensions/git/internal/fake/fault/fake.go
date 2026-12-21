package fault

type Fake struct {
	queued map[CallName][]Error
}

func NewFaults() *Fake {
	return &Fake{queued: map[CallName][]Error{}}
}

func (f *Fake) Inject(
	call CallName,
	failure Error,
	times int,
) {
	for range times {
		f.queued[call] = append(f.queued[call], failure)
	}
}

func (f *Fake) Trip(call CallName) error {
	queue := f.queued[call]
	if len(queue) == 0 {
		return nil
	}
	f.queued[call] = queue[1:]
	return queue[0]
}
