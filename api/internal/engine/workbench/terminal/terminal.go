package terminal

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/model"
)

const (
	terminateGrace = 3 * time.Second
	writeWait      = 10 * time.Second
)

func New(
	profileReader ProfileReader,
	profileWriter ProfileWriter,
	themes ThemeStore,
	opts Options,
) (
	e *Engine,
) {
	ticks, release := maintenanceTicks(opts)
	e = &Engine{
		profileReader: profileReader,
		profileWriter: profileWriter,
		themes:        themes,
		renderer:      renderer{build: model.New},
		entries:       make(map[string]*sessionEntry),
		byOwner:       make(map[string]map[string]*sessionEntry),
		sessions:      opts.Sessions,
		home:          opts.Home,
		clock:         opts.Clock,
		limits:        opts.Limits,
		stop:          make(chan struct{}),
		maintDone:     make(chan struct{}),
		releaseTicks:  release,
	}
	go e.maintain(ticks)
	return e
}

func maintenanceTicks(
	opts Options,
) (
	ticks <-chan time.Time,
	release func(),
) {
	if opts.Ticks != nil {
		return opts.Ticks, func() {}
	}
	ticker := time.NewTicker(opts.Limits.MaintenanceTick)
	return ticker.C, ticker.Stop
}
