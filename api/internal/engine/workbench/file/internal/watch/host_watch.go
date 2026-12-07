package watch

import "sync/atomic"

type hostWatch struct {
	proc    Proc
	current atomic.Bool
}

func (hw *hostWatch) stop() {
	hw.current.Store(false)
	hw.proc.Stop()
}
