package pool

type member struct {
	lane     Lane
	instance Instance
	busy     bool
	parked   chan struct{}
}

func (m *member) claim() {
	if m.parked != nil {
		close(m.parked)
		m.parked = nil
	}
	m.busy = true
}
