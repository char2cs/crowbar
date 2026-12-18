package internal

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
	"github.com/char2cs/crowbar/api/internal/core/bootgate"
	"github.com/char2cs/crowbar/api/internal/core/exposure"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/perf"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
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
) (
	report bootgate.Report,
) {
	b := &bootReport{}
	b.session.Store(session)
	report = b.report()
	return report
}

func NewServing(
	t *testing.T,
	server *http.Server,
	listeners ...net.Listener,
) (
	c *Container,
) {
	t.Helper()
	hooks, err := hooklistener.Listen(context.Background(), http.NewServeMux(), noPublish{})
	require.NoError(t, err)
	c = &Container{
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

func testEnv(
	t *testing.T,
) env {
	t.Helper()
	h, err := home.At(t.TempDir())
	require.NoError(t, err)
	return env{
		cfg: rootOpts{clock: newWallClock(), budget: newWallClock()}, home: h, address: "unix://" + h.Socket(), crowbarBin: "/bin/crowbar",
		clock: newWallClock(), budget: newWallClock(), logger: slog.Default(), perf: perf.New(), gate: http.NotFoundHandler(), migration: migratetest.NoPostOpen(),
	}
}

func stepsThrough(
	t *testing.T,
	last string,
) []step {
	t.Helper()
	all := buildSteps()
	at := slices.IndexFunc(all, func(s step) bool { return s.name == last })
	require.GreaterOrEqual(t, at, 0, last)
	return all[:at+1]
}

func fullLayers(
	t *testing.T,
) layers {
	t.Helper()
	root, err := os.MkdirTemp("", "internal-steps")
	require.NoError(t, err)
	h, err := home.At(root)
	require.NoError(t, err)
	e := testEnv(t)
	e.home, e.address = h, "unix://"+h.Socket()
	opened, err := openStack(context.Background(), e, buildSteps())
	require.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, opened.close(context.Background()))
		assert.NoError(t, os.RemoveAll(root))
	})
	return opened.layers
}

func seedImportedFolder(
	t *testing.T,
	in layers,
	args migration.ImplArgs,
	id string,
) {
	t.Helper()
	spaces, err := args.Spaces.Open(t.Context(), in.adapters.Home())
	require.NoError(t, err)
	user, err := domainfolder.New(id, "imported-space", domainfolder.UserOwner(), "")
	require.NoError(t, err)
	user.Style.Label = id
	require.NoError(t, spaces.PutSpace(t.Context(), space.Space{ID: "imported-space", Name: "Imported", Root: t.TempDir()}))
	require.NoError(t, spaces.PutFolder(t.Context(), user))
}
