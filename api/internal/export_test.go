package internal

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	crowbarapi "github.com/char2cs/crowbar/api/internal/api"
	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/core/exposure"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/perf"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
	"github.com/char2cs/crowbar/api/internal/internal/system"
	"github.com/char2cs/crowbar/api/internal/option"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
)

func NewHTTPServer(
	handler http.Handler,
	idleTimeout time.Duration,
) *http.Server {
	return newHTTPServer(handler, idleTimeout)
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
		hooks:     hooks,
	}
	s, err := stack.Open(t.Context(), stack.Env{}, []stack.Step{{Name: "hooks", Open: func(
		_ context.Context,
		_ stack.Env,
		in stack.Layers,
	) (
		stack.Layers,
		stack.Closer,
		error,
	) {
		return in, func(context.Context) error { return hooks.Close() }, nil
	}}})
	require.NoError(t, err)
	c.stack = s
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
) stack.Env {
	t.Helper()
	h, err := home.At(t.TempDir())
	require.NoError(t, err)
	return stack.Env{
		Config: option.Config{Clock: system.NewClock(), Budget: system.NewClock()}, Home: h, Address: "unix://" + h.Socket(), CrowbarBin: "/bin/crowbar",
		Clock: system.NewClock(), Budget: system.NewClock(), Logger: slog.Default(), Perf: perf.New(), Gate: http.NotFoundHandler(), Migration: migratetest.NoPostOpen(),
	}
}

func stepsThrough(
	t *testing.T,
	c *Container,
	last string,
) []stack.Step {
	t.Helper()
	all := c.buildSteps()
	at := slices.IndexFunc(all, func(s stack.Step) bool { return s.Name == last })
	require.GreaterOrEqual(t, at, 0, last)
	return all[:at+1]
}

type builtStack struct {
	stack.Layers
	hooks *hooklistener.Listener
	hub   stream.Hub
	api   *crowbarapi.Container
}

func fullLayers(
	t *testing.T,
) builtStack {
	t.Helper()
	root, err := os.MkdirTemp("", "internal-steps")
	require.NoError(t, err)
	h, err := home.At(root)
	require.NoError(t, err)
	e := testEnv(t)
	e.Home, e.Address = h, "unix://"+h.Socket()
	c := &Container{}
	opened, err := stack.Open(context.Background(), e, c.buildSteps())
	require.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, opened.Close(context.Background()))
		assert.NoError(t, os.RemoveAll(root))
	})
	return builtStack{Layers: opened.Layers, hooks: c.hooks, hub: c.hub, api: c.api}
}

func seedImportedFolder(
	t *testing.T,
	in stack.Layers,
	args migration.ImplArgs,
	id string,
) {
	t.Helper()
	spaces, err := args.Spaces.Open(t.Context(), in.Adapters.Home())
	require.NoError(t, err)
	user, err := domainfolder.New(id, "imported-space", domainfolder.UserOwner(), "")
	require.NoError(t, err)
	user.Style.Label = id
	require.NoError(t, spaces.PutSpace(t.Context(), space.Space{ID: "imported-space", Name: "Imported", Root: t.TempDir()}))
	require.NoError(t, spaces.PutFolder(t.Context(), user))
}

type journal struct {
	events []string
}

var errStepFailed = errors.New("step failed")

func failClose(
	context.Context,
) error {
	return errStepFailed
}

func closing(
	shut stack.Closer,
) func(
	context.Context,
	stack.Env,
	stack.Layers,
) (
	stack.Layers,
	stack.Closer,
	error,
) {
	return func(
		_ context.Context,
		_ stack.Env,
		in stack.Layers,
	) (
		stack.Layers,
		stack.Closer,
		error,
	) {
		return in, shut, nil
	}
}

func (j *journal) steps(
	names ...string,
) []stack.Step {
	steps := make([]stack.Step, len(names))
	for i, name := range names {
		steps[i] = stack.Step{Name: name, Open: closing(func(context.Context) error {
			j.events = append(j.events, "close "+name)
			return nil
		})}
	}
	return steps
}

func (j *journal) closes() (closes []string) {
	for _, event := range j.events {
		if strings.HasPrefix(event, "close ") {
			closes = append(closes, event)
		}
	}
	return closes
}

func (j *journal) record(
	name string,
	next stack.Step,
) stack.Step {
	return stack.Step{Name: name, Open: func(
		ctx context.Context,
		e stack.Env,
		in stack.Layers,
	) (
		stack.Layers,
		stack.Closer,
		error,
	) {
		j.events = append(j.events, "open "+name)
		out, shut, err := next.Open(ctx, e, in)
		if err != nil {
			return out, nil, err
		}
		return out, func(ctx context.Context) error {
			j.events = append(j.events, "close "+name)
			if shut == nil {
				return nil
			}
			return shut(ctx)
		}, nil
	}}
}
