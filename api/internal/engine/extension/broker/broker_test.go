package broker_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/fetch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/stream"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/argument"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/keychain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
	"github.com/char2cs/crowbar/api/internal/internal/system"
)

const (
	owner      = "ext-a"
	otherOwner = "ext-b"
	shortDrain = 50 * time.Millisecond
	shortGrace = 50 * time.Millisecond
	secretName = "token"
	exitWait   = 5 * time.Second
)

var (
	_ extensionlife.ReconcileSweep = broker.Broker{}.Sweeper
	_ extensionlife.CommandSecrets = broker.Broker{}.Purger
)

type memoryBackend struct {
	items map[string]string
}

func (m memoryBackend) Get(
	key string,
) (
	value string,
	err error,
) {
	value, ok := m.items[key]
	if !ok {
		return "", keychain.ErrSecretMissing
	}
	return value, nil
}

func (m memoryBackend) Set(
	key string,
	value string,
) error {
	m.items[key] = value
	return nil
}

func (m memoryBackend) Delete(
	key string,
) error {
	delete(m.items, key)
	return nil
}

type fixture struct {
	broker broker.Broker
	home   string
	space  string
}

type noListeners struct{}

func (noListeners) Listening() (
	[]netip.AddrPort,
	error,
) {
	return nil, nil
}

func transportOf(
	server *httptest.Server,
) (
	transport *http.Transport,
) {
	transport, _ = server.Client().Transport.(*http.Transport)
	return transport
}

func newFixture(
	t *testing.T,
	transport *http.Transport,
) (
	fx fixture,
) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	space := filepath.Join(home, "space")
	require.NoError(t, os.Mkdir(space, 0o755))
	limits := broker.DefaultLimits()
	limits.DrainWait = shortDrain
	limits.Grace = shortGrace
	b, err := broker.New(
		[]string{"PATH=" + os.Getenv("PATH")},
		limits,
		system.NewClock(),
		t.TempDir(),
		home,
		transport,
		noListeners{},
		memoryBackend{items: map[string]string{}},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	require.NoError(t, err)
	return fixture{broker: b, home: home, space: space}
}

func (fx fixture) scope() (
	scope tree.Scope,
) {
	return tree.Scope{Space: fx.space}
}

func (fx fixture) shell(
	script string,
) (
	spec launch.Spec,
) {
	return launch.Spec{
		Owner:    owner,
		Template: "sh",
		Program:  "sh",
		Args:     []string{"-c", script},
		Dir:      fx.space,
		Roots:    []string{fx.space},
		Env:      []string{"PATH=" + os.Getenv("PATH")},
	}
}

func collect(
	t *testing.T,
	proc broker.Process,
) (
	stdout string,
) {
	t.Helper()
	var data []byte
	for {
		chunk, err := proc.Read(context.Background())
		if err != nil {
			require.ErrorIs(t, err, io.EOF)
			return string(data)
		}
		if chunk.Stream == stream.Stdout {
			data = append(data, chunk.Data...)
		}
	}
}

func TestBrokerRunsPrograms(t *testing.T) {
	tests := []struct {
		name       string
		script     string
		wantStdout string
		wantCode   int
	}{
		{name: "output and exit code", script: `echo hello; exit 3`, wantStdout: "hello\n", wantCode: 3},
		{name: "no output", script: `exit 0`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fx := newFixture(t, &http.Transport{})
			proc, err := fx.broker.Runner.Run(context.Background(), fx.shell(tt.script))
			require.NoError(t, err)
			stdout := collect(t, proc)
			code, err := proc.Wait(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantStdout, stdout)
			require.Equal(t, tt.wantCode, code)
		})
	}
}

func TestBrokerRunRefusesWorkingDirectoriesOutsideTheRoots(t *testing.T) {
	fx := newFixture(t, &http.Transport{})
	spec := fx.shell(`exit 0`)
	spec.Dir = fx.home

	_, err := fx.broker.Runner.Run(context.Background(), spec)

	require.ErrorIs(t, err, argument.ErrWorkdirOutsideRoots)
}

func TestBrokerDrainStopsCoveredProcessesOnly(t *testing.T) {
	tests := []struct {
		name    string
		scope   launch.StopScope
		require func(t *testing.T, proc broker.Process)
	}{
		{name: "same owner", scope: launch.StopScope{Owner: owner}, require: requireCancelled},
		{name: "same template", scope: launch.StopScope{Owner: owner, Template: "sh"}, require: requireCancelled},
		{name: "other template", scope: launch.StopScope{Owner: owner, Template: "make"}, require: requireRunning},
		{name: "other owner", scope: launch.StopScope{Owner: otherOwner}, require: requireRunning},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fx := newFixture(t, &http.Transport{})
			proc, err := fx.broker.Runner.Run(context.Background(), fx.shell(`exec sleep 30`))
			require.NoError(t, err)

			fx.broker.Runner.Drain(context.Background(), tt.scope)

			tt.require(t, proc)
		})
	}
}

func requireCancelled(
	t *testing.T,
	proc broker.Process,
) {
	t.Helper()
	_, err := proc.Wait(context.Background())
	require.ErrorIs(t, err, fault.ErrCancelled)
}

func requireRunning(
	t *testing.T,
	proc broker.Process,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), shortDrain)
	defer cancel()
	_, err := proc.Wait(ctx)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	proc.Drop()
}

func TestBrokerSweepOnAnEmptyRunDirectory(t *testing.T) {
	fx := newFixture(t, &http.Transport{})

	require.NoError(t, fx.broker.Sweeper.Sweep(context.Background()))
}

func TestBrokerFiles(t *testing.T) {
	fx := newFixture(t, &http.Transport{})
	scope := fx.scope()
	dir := filepath.Join(fx.space, "dir")
	file := filepath.Join(dir, "a.txt")
	moved := filepath.Join(dir, "b.txt")

	require.NoError(t, fx.broker.Writer.Mkdir(scope, dir))
	require.NoError(t, fx.broker.Writer.Write(scope, file, []byte("hello world")))

	data, err := fx.broker.Reader.Read(scope, file, 6, 5)
	require.NoError(t, err)
	require.Equal(t, "world", string(data))

	entry, err := fx.broker.Reader.Stat(scope, file)
	require.NoError(t, err)
	require.Equal(t, tree.KindFile, entry.Kind)
	require.EqualValues(t, len("hello world"), entry.Size)

	require.NoError(t, fx.broker.Writer.Rename(scope, file, moved))
	entries, err := fx.broker.Reader.List(scope, dir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	require.Equal(t, "b.txt", entries[0].Name)

	require.NoError(t, fx.broker.Remover.Remove(scope, dir, tree.DepthTree))
	_, err = os.Stat(dir)
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestBrokerFilesRefuse(t *testing.T) {
	fx := newFixture(t, &http.Transport{})
	scope := fx.scope()
	tests := []struct {
		name string
		path string
		want error
	}{
		{name: "relative path", path: "a.txt", want: rejection.ErrPathNotAbsolute},
		{name: "outside the roots", path: filepath.Join(fx.home, "other.txt"), want: rejection.ErrPathOutsideRoots},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := fx.broker.Reader.Read(scope, tt.path, 0, 1)
			require.ErrorIs(t, err, tt.want)
		})
	}
}

func TestBrokerFetchesOverHTTPS(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = w.Write([]byte("pong"))
	}))
	defer server.Close()
	fx := newFixture(t, transportOf(server))
	host, err := url.Parse(server.URL)
	require.NoError(t, err)

	res, err := fx.broker.Fetcher.Fetch(context.Background(), fetch.Request{
		Method: http.MethodGet,
		URL:    server.URL,
		Hosts:  []string{host.Hostname()},
	})

	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.Status)
	require.Equal(t, "pong", string(res.Body))
}

func TestBrokerFetchRefusesUngrantedHosts(t *testing.T) {
	fx := newFixture(t, &http.Transport{})

	_, err := fx.broker.Fetcher.Fetch(context.Background(), fetch.Request{
		Method: http.MethodGet,
		URL:    "https://example.com/",
		Hosts:  []string{"other.example"},
	})

	require.ErrorIs(t, err, fault.ErrInvalid)
}

type listening []netip.AddrPort

func (l listening) Listening() (
	[]netip.AddrPort,
	error,
) {
	return l, nil
}

func TestBrokerKeepsExtensionsOffTheEngine(t *testing.T) {
	daemon := httptest.NewServer(http.NotFoundHandler())
	defer daemon.Close()
	engine := listening{netip.MustParseAddrPort(daemon.Listener.Addr().String())}
	built, err := broker.New(nil, broker.DefaultLimits(), system.NewClock(), t.TempDir(), t.TempDir(),
		&http.Transport{}, engine, &memoryBackend{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	require.NoError(t, err)

	_, err = built.Fetcher.Fetch(context.Background(), fetch.Request{Method: http.MethodGet, URL: daemon.URL, Hosts: []string{fetch.AnyHost}})

	require.ErrorContains(t, err, "Crowbar's own address")
}

func TestBrokerPurgeDeletesOnlyTheExtensionsSecrets(t *testing.T) {
	fx := newFixture(t, &http.Transport{})
	require.NoError(t, fx.broker.Secrets.Set(owner, secretName, "value"))
	require.NoError(t, fx.broker.Secrets.Set(otherOwner, secretName, "kept"))

	require.NoError(t, fx.broker.Purger.Purge(context.Background(), owner))

	_, found, err := fx.broker.Secrets.Get(owner, secretName)
	require.NoError(t, err)
	require.False(t, found)
	value, found, err := fx.broker.Secrets.Get(otherOwner, secretName)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "kept", value)
}

func TestBrokerPurgeHonoursACancelledContext(t *testing.T) {
	fx := newFixture(t, &http.Transport{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	require.ErrorIs(t, fx.broker.Purger.Purge(ctx, owner), context.Canceled)
}

func TestBrokerSecrets(t *testing.T) {
	fx := newFixture(t, &http.Transport{})

	_, found, err := fx.broker.Secrets.Get(owner, secretName)
	require.NoError(t, err)
	require.False(t, found)

	require.NoError(t, fx.broker.Secrets.Set(owner, secretName, "value"))
	value, found, err := fx.broker.Secrets.Get(owner, secretName)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "value", value)

	_, found, err = fx.broker.Secrets.Get(otherOwner, secretName)
	require.NoError(t, err)
	require.False(t, found)

	require.NoError(t, fx.broker.Secrets.Delete(owner, secretName))
	_, found, err = fx.broker.Secrets.Get(owner, secretName)
	require.NoError(t, err)
	require.False(t, found)
}

func TestBrokerReportsEveryExitOnce(t *testing.T) {
	tests := []exitCase{
		{name: "normal exit", run: exitNormally},
		{name: "drop", run: dropRunning},
		{name: "timeout", run: timeOut},
		{name: "drain", run: drainRunning},
		{name: "spawn failure", run: failToSpawn},
		{name: "refused working directory", run: failToPrepare},
		{name: "no slot", run: failToGetASlot},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

type exitCase struct {
	name string
	run  func(t *testing.T, fx fixture, spec launch.Spec)
}

func (c exitCase) check(t *testing.T) {
	fx := newFixture(t, &http.Transport{})
	exits := make(chan struct{}, 4)
	spec := fx.shell(`exec sleep 30`)
	spec.OnExit = func() { exits <- struct{}{} }

	c.run(t, fx, spec)

	requireOneExit(t, fx, exits)
}

func requireOneExit(
	t *testing.T,
	fx fixture,
	exits chan struct{},
) {
	t.Helper()
	select {
	case <-exits:
	case <-time.After(exitWait):
		require.FailNow(t, "the exit was not reported")
	}
	fx.broker.Runner.Drain(context.Background(), launch.StopScope{})
	require.Empty(t, exits)
}

func exitNormally(
	t *testing.T,
	fx fixture,
	spec launch.Spec,
) {
	t.Helper()
	spec.Args = []string{"-c", `exit 0`}
	proc, err := fx.broker.Runner.Run(context.Background(), spec)
	require.NoError(t, err)
	_, err = proc.Wait(context.Background())
	require.NoError(t, err)
}

func dropRunning(
	t *testing.T,
	fx fixture,
	spec launch.Spec,
) {
	t.Helper()
	proc, err := fx.broker.Runner.Run(context.Background(), spec)
	require.NoError(t, err)
	proc.Drop()
	proc.Drop()
}

func timeOut(
	t *testing.T,
	fx fixture,
	spec launch.Spec,
) {
	t.Helper()
	spec.Timeout = shortDrain
	proc, err := fx.broker.Runner.Run(context.Background(), spec)
	require.NoError(t, err)
	_, err = proc.Wait(context.Background())
	require.ErrorIs(t, err, fault.ErrTimeout)
}

func drainRunning(
	t *testing.T,
	fx fixture,
	spec launch.Spec,
) {
	t.Helper()
	_, err := fx.broker.Runner.Run(context.Background(), spec)
	require.NoError(t, err)
	fx.broker.Runner.Drain(context.Background(), launch.StopScope{Owner: owner})
}

func failToSpawn(
	t *testing.T,
	fx fixture,
	spec launch.Spec,
) {
	t.Helper()
	spec.Program = "crowbar-no-such-program"
	_, err := fx.broker.Runner.Run(context.Background(), spec)
	require.ErrorIs(t, err, argument.ErrProgramNotFound)
}

func failToPrepare(
	t *testing.T,
	fx fixture,
	spec launch.Spec,
) {
	t.Helper()
	spec.Dir = fx.home
	_, err := fx.broker.Runner.Run(context.Background(), spec)
	require.ErrorIs(t, err, argument.ErrWorkdirOutsideRoots)
}

func failToGetASlot(
	t *testing.T,
	fx fixture,
	spec launch.Spec,
) {
	t.Helper()
	for range quota.ProcessesPerExtension {
		_, err := fx.broker.Runner.Run(context.Background(), fx.shell(`exec sleep 30`))
		require.NoError(t, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := fx.broker.Runner.Run(ctx, spec)
	require.ErrorIs(t, err, context.Canceled)
}
