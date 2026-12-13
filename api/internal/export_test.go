package internal

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
	"github.com/char2cs/crowbar/api/internal/core/bootgate"
	"github.com/char2cs/crowbar/api/internal/core/exposure"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

const StartingMessage = startingMessage

func WithMigrateLog(
	l *slog.Logger,
) Option {
	return func(o *rootOpts) {
		o.migrateLog = l
	}
}

func NewHTTPServer(
	handler http.Handler,
	idleTimeout time.Duration,
) *http.Server {
	return newHTTPServer(handler, idleTimeout)
}

func WarnHaltedBoot(
	err error,
) {
	warnHaltedBoot(err)
}

func ReportOf(
	session *migrate.Session,
) bootgate.Report {
	b := &bootReport{}
	b.session.Store(session)
	return b.report()
}

func NewServing(
	t *testing.T,
	server *http.Server,
	listeners ...net.Listener,
) *Container {
	t.Helper()
	hooks, err := hooklistener.Listen(context.Background(), http.NewServeMux(), noPublish{})
	require.NoError(t, err)
	c := &Container{
		exposure:  exposure.New(exposure.Config{}),
		server:    server,
		listeners: listeners,
		serveErr:  make(chan error, len(listeners)+1),
		stack: &stack{
			layers: layers{hooks: hooks},
			opened: []opened{{name: "hooks", close: func(context.Context) error { return hooks.Close() }}},
		},
	}
	for _, ln := range listeners {
		c.serve(func() error { return server.Serve(ln) })
	}
	t.Cleanup(c.Close)
	return c
}

type noPublish struct{}

func (noPublish) Publish(
	string,
) error {
	return nil
}
