package internal

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/api/middleware"
	"github.com/char2cs/crowbar/api/internal/core/bootgate"
	"github.com/char2cs/crowbar/api/internal/core/computer"
	"github.com/char2cs/crowbar/api/internal/core/exposure"
	"github.com/char2cs/crowbar/api/internal/core/gateway"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/metadata"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratehalt "github.com/char2cs/crowbar/api/internal/core/migrate/halt"

	"github.com/char2cs/crowbar/api/internal/core/paths"
	"github.com/char2cs/crowbar/api/internal/core/perf"
	"github.com/char2cs/crowbar/api/internal/internal/boot"
	stepmigrate "github.com/char2cs/crowbar/api/internal/internal/migrate"
	"github.com/char2cs/crowbar/api/internal/internal/silent"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
	"github.com/char2cs/crowbar/api/internal/internal/system"
	"github.com/char2cs/crowbar/api/internal/option"
)

func New(
	ctx context.Context,
	host string,
	staticFS fs.FS,
	options ...option.Option,
) (
	c *Container,
	err error,
) {
	cfg := option.Config{Clock: system.NewClock(), Budget: system.NewClock()}
	for _, o := range options {
		o(&cfg)
	}
	h, err := home.ResolveDir(cfg.HomeDir)
	if err != nil {
		return nil, fmt.Errorf("internal: home: %w", err)
	}
	meta, err := metadata.Load()
	if err != nil {
		return nil, fmt.Errorf("internal: metadata: %w", err)
	}
	version := meta.Version.Number
	report := &boot.Report{}
	gate, err := bootgate.New(version, report.Current, middleware.CORSHandler)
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
	c.silent = silent.Watch(c.server)
	for _, ln := range listeners {
		c.serve(func() error { return c.server.Serve(ln) })
	}
	c.exposure = exposure.New(exposure.Config{
		Root:       h.Root(),
		NewServer:  func() *http.Server { return newHTTPServer(c.gate, idleConnTimeout) },
		Listen:     exposure.NetListen,
		Interfaces: net.InterfaceAddrs,
		LocalName:  computer.SystemLocal,
	})
	if err = c.exposure.Start(bootExposed); err != nil {
		return nil, errors.Join(fmt.Errorf("internal: device listener: %w", err), c.release())
	}

	c.session, err = migration.Begin(ctx, h, apply.Options{Version: version, Log: cfg.MigrateLog})
	if err != nil {
		return nil, errors.Join(fmt.Errorf("internal: migrate: %w", err), c.release())
	}
	report.Publish(c.session)
	if err = c.boot(ctx, cfg, staticFS); err != nil {
		if c.session.Halt() == nil {
			return nil, errors.Join(err, c.release())
		}
		boot.WarnHalted(err)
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

func (c *Container) boot(
	ctx context.Context,
	cfg option.Config,
	staticFS fs.FS,
) error {
	if halt := c.session.Halt(); halt != nil {
		return halt
	}
	if err := c.session.RunPreOpen(ctx, stepmigrate.Observe(cfg.CommitHook, migration.PreOpenImpls())); err != nil {
		return fmt.Errorf("internal: migrate: %w", err)
	}
	crowbarBin, err := paths.SelfExecutable()
	if err != nil {
		return fmt.Errorf("internal: executable: %w", err)
	}
	s, err := stack.Open(ctx, stack.Env{
		Config: cfg, Home: c.home, Address: c.Address(), Version: c.version, Exposure: c.exposure, CrowbarBin: crowbarBin,
		Clock: cfg.Clock, Budget: cfg.Budget, Logger: slog.Default(), Perf: perf.New(), Gate: c.gate, StaticFS: staticFS, Migration: c.session,
	}, c.buildSteps())
	if err != nil {
		return err
	}
	c.stack = s
	if err = c.gate.Open(c.api.Handler()); err != nil {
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

func (c *Container) Halt() *migratehalt.Halt {
	return c.session.Halt()
}
