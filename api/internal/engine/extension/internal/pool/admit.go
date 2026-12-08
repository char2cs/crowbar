package pool

func (p *Pool) admit(
	lane Lane,
	overflow Overflow,
) (
	a admission,
	err error,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return a, closed()
	}
	state := &p.lanes[lane]
	if m := state.idle(); m != nil {
		m.claim()
		return admission{member: m}, nil
	}
	openable := p.canOpen(lane)
	delay := openable && lane == User && len(state.members) > 0
	if openable && !delay {
		return admission{member: p.reserve(lane), fresh: true}, nil
	}
	if overflow == Refuse && !openable {
		return a, busy()
	}
	w := newWaiter()
	state.waiters = append(state.waiters, w)
	return admission{waiter: w, delay: delay}, nil
}

func (p *Pool) reserve(
	lane Lane,
) (
	m *member,
) {
	m = &member{lane: lane, busy: true}
	state := &p.lanes[lane]
	state.members = append(state.members, m)
	return m
}
