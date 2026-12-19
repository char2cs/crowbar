package terminal

import (
	"errors"
	"time"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/birth"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/palette"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/persist"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/reap"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/renderer"
	profilerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/profile"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/stream"
)

type Engine struct {
	reg     *registry.Registry
	life    *lifecycle.Lifecycle
	birth   *birth.Birth
	stream  *stream.Stream
	maint   *ceiling.Maintainer
	catalog *catalog.Catalog
	host    *palette.Host
}

type Options struct {
	Sessions SessionStore
	Home     string
	Clock    func() time.Time
	Ticks    <-chan time.Time
	Limits   Limits
}

func New(
	profileReader ProfileReader,
	profileWriter ProfileWriter,
	themes ThemeStore,
	opts Options,
) *Engine {
	reg := registry.New()
	reaps := &reap.Tracker{}
	store := persist.New(opts.Sessions, opts.Home, opts.Clock)
	life := lifecycle.New(reg, store, reaps, opts.Clock)
	host := palette.NewHost(themes)
	born := birth.New(reg, life, store, reaps, renderer.New(), themes, profileReader, opts.Limits.MaxSessions)
	ticks, release := maintenanceTicks(opts)
	return &Engine{
		reg:     reg,
		life:    life,
		birth:   born,
		stream:  stream.New(reg, born, store, host),
		maint:   ceiling.Start(ceiling.New(reg, life, store, opts.Limits), ticks, release),
		catalog: catalog.New(profileReader, profileWriter),
		host:    host,
	}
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

var ErrSessionNotFound = domainterminal.ErrSessionNotFound

var ErrShuttingDown = reap.ErrShuttingDown

var ErrCommandNotFound = domainterminal.ErrCommandNotFound

var ErrScreenStateUnavailable = errors.New("terminal: screen state unavailable")

var ErrProfileNotFound = catalog.ErrNotFound

var ErrThemeUnparseable = palette.ErrUnparseable

var ErrProfileIDMissing = profilerow.ErrIDMissing
