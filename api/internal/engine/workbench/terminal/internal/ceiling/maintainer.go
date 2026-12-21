package ceiling

import (
	"context"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/safego"
)

type Maintainer struct {
	ceiling *Ceiling
	stop    chan struct{}
	once    sync.Once
	done    chan struct{}
	release func()
}

func Start(
	ceiling *Ceiling,
	ticks <-chan time.Time,
	release func(),
) (
	m *Maintainer,
) {
	m = &Maintainer{
		ceiling: ceiling,
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
		release: release,
	}
	go m.run(ticks)
	return m
}

func (m *Maintainer) run(
	ticks <-chan time.Time,
) {
	defer safego.Recover("terminal.maintain")
	defer close(m.done)
	for {
		select {
		case <-m.stop:
			return
		case <-ticks:
			m.ceiling.Sweep(context.Background())
		}
	}
}

func (m *Maintainer) Stop() {
	m.once.Do(func() { close(m.stop) })
	<-m.done
	m.release()
}
