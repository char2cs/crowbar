package signal

type latch struct {
	released chan struct{}
}

func (l *latch) hold() {
	if l.released == nil {
		l.released = make(chan struct{})
	}
}

func (l *latch) release() {
	if l.released == nil {
		return
	}
	close(l.released)
	l.released = nil
}
