package internal

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/api/middleware"
	"github.com/char2cs/crowbar/api/internal/core/bootgate"
	"github.com/char2cs/crowbar/api/internal/core/exposure"
	"github.com/char2cs/crowbar/api/internal/core/gateway"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/logring"
	"github.com/char2cs/crowbar/api/internal/core/metadata"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/paths"
	"github.com/char2cs/crowbar/api/internal/core/perf"
)

func WithHomeDir(
	dir string,
) Option {
	return func(o *rootOpts) {
		o.homeDir = dir
	}
}

func WithLogRing(
	ring logring.Ring,
) Option {
	return func(o *rootOpts) {
		o.logs = ring
	}
}

func New(
	ctx context.Context,
	host string,
	staticFS fs.FS,
	options ...Option,
) (
	c *Container,
	err error,
) {
	cfg := rootOpts{clock: newWallClock(), budget: newWallClock()}
	for _, o := range options {
		o(&cfg)
	}
	h, err := home.ResolveDir(cfg.homeDir)
	if err != nil {
		return nil, fmt.Errorf("internal: home: %w", err)
	}
	meta, err := metadata.Load()
	if err != nil {
		return nil, fmt.Errorf("internal: metadata: %w", err)
	}
	version := meta.Version.Number
	report := &bootReport{}
	gate, err := bootgate.New(version, report.report, middleware.CORSHandler)
	if err != nil {
		return nil, fmt.Errorf("internal: gate: %w", err)
	}
	bootExposed := ""
	if gateway.Exposed(host) {
		bootExposed, host = host, "unix://"
	}
	listeners, err := gateway.New(host, h.Socket())
	if err != nil {
		return nil, fmt.Errorf("internal: gateway: %w", err)
	}
	c = &Container{version: version, home: h, gate: gate, listeners: listeners, serveErr: make(chan error, len(listeners)+1)}
	c.server = newHTTPServer(c.gate, idleConnTimeout)
	for _, ln := range listeners {
		c.serve(func() error { return c.server.Serve(ln) })
	}
	c.exposure = exposure.New(exposure.Config{
		Root:       h.Root(),
		NewServer:  func() *http.Server { return newHTTPServer(c.gate, idleConnTimeout) },
		Listen:     exposure.NetListen,
		Interfaces: net.InterfaceAddrs,
	})
	if err = c.exposure.Start(bootExposed); err != nil {
		return nil, errors.Join(fmt.Errorf("internal: device listener: %w", err), c.release())
	}

	c.session, err = migration.Begin(ctx, h, migrate.Options{Version: version, Log: cfg.migrateLog})
	if err != nil {
		return nil, errors.Join(fmt.Errorf("internal: migrate: %w", err), c.release())
	}
	report.session.Store(c.session)
	if err = c.boot(ctx, cfg, staticFS); err != nil {
		if c.session.Halt() == nil {
			return nil, errors.Join(err, c.release())
		}
		warnHaltedBoot(err)
	}
	return c, nil
}

const idleConnTimeout = 2 * time.Minute

const preAuthReadTimeout = 10 * time.Second

const readHeaderTimeout = 30 * time.Second

func newHTTPServer(
	handler http.Handler,
	idleTimeout time.Duration,
) *http.Server {
	return &http.Server{Handler: handler, ReadHeaderTimeout: readHeaderTimeout, IdleTimeout: idleTimeout}
}

func warnHaltedBoot(
	err error,
) {
	if besidesHalt(err) {
		slog.Warn("internal: boot halted, and more failed", "err", err)
	}
}

func besidesHalt(
	err error,
) bool {
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		return slices.ContainsFunc(joined.Unwrap(), besidesHalt)
	}
	if next := errors.Unwrap(err); next != nil {
		return besidesHalt(next)
	}
	var halt *migrate.Halt
	return !errors.As(err, &halt)
}

func (c *Container) boot(
	ctx context.Context,
	cfg rootOpts,
	staticFS fs.FS,
) error {
	if halt := c.session.Halt(); halt != nil {
		return halt
	}
	if err := c.session.RunPreOpen(ctx, observeSteps(cfg.commitHook, migration.PreOpenImpls())); err != nil {
		return fmt.Errorf("internal: migrate: %w", err)
	}
	crowbarBin, err := paths.SelfExecutable()
	if err != nil {
		return fmt.Errorf("internal: executable: %w", err)
	}
	s, err := openStack(ctx, env{
		cfg: cfg, home: c.home, address: c.Address(), version: c.version, exposure: c.exposure, crowbarBin: crowbarBin,
		clock: cfg.clock, budget: cfg.budget, logger: slog.Default(), perf: perf.New(), gate: c.gate, staticFS: staticFS, migration: c.session,
	}, buildSteps())
	if err != nil {
		return err
	}
	c.stack = s
	if err = c.gate.Open(s.layers.api.Handler()); err != nil {
		return fmt.Errorf("internal: open gate: %w", err)
	}
	return nil
}

func addressOf(
	listener net.Listener,
) string {
	if addr, ok := listener.Addr().(*net.UnixAddr); ok {
		return "unix://" + addr.Name
	}
	return "tcp://" + listener.Addr().String()
}

func (c *Container) Address() string {
	return addressOf(c.listeners[0])
}

func (c *Container) Version() string {
	return c.version
}

func (c *Container) Home() string {
	return c.home.Root()
}

func (c *Container) Halt() *migrate.Halt {
	return c.session.Halt()
}
